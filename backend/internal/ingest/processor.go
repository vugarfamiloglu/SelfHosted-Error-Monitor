package ingest

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/sentinel/backend/internal/config"
	"github.com/sentinel/backend/internal/models"
)

// NotifyHook fires when an issue is new OR experiences a burst.
// Decoupled from the notifier package so we can hot-swap implementations.
type NotifyHook func(projectID string, issue *models.Issue, reason string)

// Processor takes a raw event from an SDK and:
//   1. Computes the fingerprint.
//   2. Finds or creates the matching Issue (atomically).
//   3. Stores the Event.
//   4. Updates the Issue's counters and last_seen.
//   5. Decides whether to fire a notification (new issue, or burst).
//
// All writes happen under a per-project mutex to keep the
// "find-or-create issue + update counters" sequence consistent without
// taking SQLite's write lock for too long.
type Processor struct {
	db   *sql.DB
	cfg  *config.Config
	hook NotifyHook

	mu        sync.Mutex
	perProj   map[string]*sync.Mutex
}

func NewProcessor(db *sql.DB, cfg *config.Config) *Processor {
	return &Processor{db: db, cfg: cfg, perProj: map[string]*sync.Mutex{}}
}

func (p *Processor) SetNotifyHook(h NotifyHook) { p.hook = h }

func (p *Processor) lockFor(projectID string) *sync.Mutex {
	p.mu.Lock()
	defer p.mu.Unlock()
	m, ok := p.perProj[projectID]
	if !ok {
		m = &sync.Mutex{}
		p.perProj[projectID] = m
	}
	return m
}

// ProjectByPublicKey is exposed so the HTTP layer can resolve the DSN before
// handing the event off to the processor.
func (p *Processor) ProjectByPublicKey(ctx context.Context, key string) (*models.Project, error) {
	var proj models.Project
	var channels string
	err := p.db.QueryRowContext(ctx, `
		SELECT id, user_id, name, slug, platform, public_key, notification_channel_ids, created_at
		FROM projects WHERE public_key = ?`, key).Scan(
		&proj.ID, &proj.UserID, &proj.Name, &proj.Slug, &proj.Platform,
		&proj.PublicKey, &channels, &proj.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("invalid public key")
		}
		return nil, err
	}
	_ = json.Unmarshal([]byte(channels), &proj.NotificationChannelIDs)
	return &proj, nil
}

func (p *Processor) Ingest(ctx context.Context, proj *models.Project, ev *models.Event) (*models.Issue, error) {
	now := time.Now().UTC()
	if ev.OccurredAt.IsZero() {
		ev.OccurredAt = now
	}
	ev.ReceivedAt = now
	ev.ProjectID = proj.ID
	if ev.Level == "" {
		ev.Level = "error"
	}
	if ev.Platform == "" {
		ev.Platform = proj.Platform
	}
	ev.Fingerprint = Fingerprint(ev)
	ev.ID = uuid.NewString()

	lock := p.lockFor(proj.ID)
	lock.Lock()
	defer lock.Unlock()

	tx, err := p.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	issue, isNew, isBurst, err := p.upsertIssue(ctx, tx, proj, ev, now)
	if err != nil {
		return nil, err
	}
	ev.IssueID = issue.ID

	if err := p.insertEvent(ctx, tx, ev); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}

	// Notifications run outside the transaction so a slow Slack call
	// doesn't extend the SQLite write lock.
	if p.hook != nil {
		switch {
		case isNew:
			go p.hook(proj.ID, issue, "new_issue")
		case isBurst:
			go p.hook(proj.ID, issue, "burst")
		}
	}
	return issue, nil
}

func (p *Processor) upsertIssue(
	ctx context.Context, tx *sql.Tx, proj *models.Project, ev *models.Event, now time.Time,
) (*models.Issue, bool, bool, error) {
	var issue models.Issue
	var aiGen sql.NullTime

	err := tx.QueryRowContext(ctx, `
		SELECT id, project_id, fingerprint, title, culprit, level, platform, status,
		       event_count, user_count, first_seen, last_seen,
		       ai_explanation, ai_suggestion, ai_generated_at
		FROM issues WHERE project_id = ? AND fingerprint = ?`,
		proj.ID, ev.Fingerprint,
	).Scan(
		&issue.ID, &issue.ProjectID, &issue.Fingerprint, &issue.Title, &issue.Culprit,
		&issue.Level, &issue.Platform, &issue.Status,
		&issue.EventCount, &issue.UserCount, &issue.FirstSeen, &issue.LastSeen,
		&issue.AIExplanation, &issue.AISuggestion, &aiGen)

	isNew := false
	isBurst := false

	if errors.Is(err, sql.ErrNoRows) {
		issue = models.Issue{
			ID:          uuid.NewString(),
			ProjectID:   proj.ID,
			Fingerprint: ev.Fingerprint,
			Title:       IssueTitle(ev),
			Culprit:     Culprit(ev),
			Level:       ev.Level,
			Platform:    ev.Platform,
			Status:      "unresolved",
			EventCount:  1,
			FirstSeen:   ev.OccurredAt,
			LastSeen:    ev.OccurredAt,
		}
		_, err = tx.ExecContext(ctx, `
			INSERT INTO issues (id, project_id, fingerprint, title, culprit, level, platform,
				status, event_count, first_seen, last_seen)
			VALUES (?, ?, ?, ?, ?, ?, ?, 'unresolved', 1, ?, ?)`,
			issue.ID, issue.ProjectID, issue.Fingerprint, issue.Title, issue.Culprit,
			issue.Level, issue.Platform, issue.FirstSeen, issue.LastSeen)
		if err != nil {
			return nil, false, false, err
		}
		isNew = true
	} else if err != nil {
		return nil, false, false, err
	} else {
		// Detect a burst: count events for this issue in the configured window
		// BEFORE inserting this one. If we're crossing the threshold now, fire.
		windowStart := now.Add(-time.Duration(p.cfg.BurstWindowMinutes) * time.Minute)
		var recent int
		err = tx.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM events WHERE issue_id = ? AND occurred_at >= ?`,
			issue.ID, windowStart).Scan(&recent)
		if err == nil && recent+1 >= p.cfg.BurstThreshold {
			// Only fire once per burst window — check the issue's last_seen as
			// a cheap proxy: if the last seen was inside this window already,
			// we've likely already notified.
			isBurst = recent+1 == p.cfg.BurstThreshold
		}

		// If the issue was previously resolved and the same fingerprint recurs,
		// reopen it — that's a regression.
		newStatus := issue.Status
		if issue.Status == "resolved" {
			newStatus = "unresolved"
			isNew = true // treat as "new" for notification purposes
		}

		_, err = tx.ExecContext(ctx, `
			UPDATE issues
			SET event_count = event_count + 1,
			    last_seen = MAX(last_seen, ?),
			    level = ?,
			    status = ?
			WHERE id = ?`,
			ev.OccurredAt, ev.Level, newStatus, issue.ID)
		if err != nil {
			return nil, false, false, err
		}
		issue.EventCount++
		issue.Status = newStatus
		if ev.OccurredAt.After(issue.LastSeen) {
			issue.LastSeen = ev.OccurredAt
		}
	}
	return &issue, isNew, isBurst, nil
}

func (p *Processor) insertEvent(ctx context.Context, tx *sql.Tx, ev *models.Event) error {
	exc, _ := json.Marshal(ev.Exception)
	stack, _ := json.Marshal(ev.StackTrace)
	bc, _ := json.Marshal(ev.Breadcrumbs)
	tags, _ := json.Marshal(ev.Tags)
	extra, _ := json.Marshal(ev.Extra)
	user, _ := json.Marshal(ev.User)

	_, err := tx.ExecContext(ctx, `
		INSERT INTO events (id, project_id, issue_id, fingerprint, platform, release, environment,
			level, message, exception, stack_trace, breadcrumbs, tags, extra, user_payload,
			received_at, occurred_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		ev.ID, ev.ProjectID, ev.IssueID, ev.Fingerprint, ev.Platform, ev.Release, ev.Environment,
		ev.Level, ev.Message, string(exc), string(stack), string(bc), string(tags), string(extra),
		string(user), ev.ReceivedAt, ev.OccurredAt)
	return err
}

// CleanupOld deletes events older than retention. Run on a schedule.
func (p *Processor) CleanupOld(ctx context.Context) error {
	cutoff := time.Now().UTC().Add(-time.Duration(p.cfg.EventRetentionDays) * 24 * time.Hour)
	res, err := p.db.ExecContext(ctx, `DELETE FROM events WHERE occurred_at < ?`, cutoff)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n > 0 {
		log.Printf("[cleanup] removed %d events older than %d days", n, p.cfg.EventRetentionDays)
	}
	return nil
}
