package notifier

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/smtp"
	"strings"
	"sync"
	"time"

	"github.com/sentinel/backend/internal/config"
	"github.com/sentinel/backend/internal/models"
)

type Event struct {
	ProjectID   string
	ProjectName string
	Reason      string // "new_issue" | "burst"
	Issue       *models.Issue
	PublicURL   string // optional dashboard URL
}

type Notifier struct {
	db  *sql.DB
	cfg *config.Config

	mu         sync.Mutex
	lastFiredAt map[string]time.Time
}

func New(db *sql.DB, cfg *config.Config) *Notifier {
	return &Notifier{db: db, cfg: cfg, lastFiredAt: map[string]time.Time{}}
}

// Notify fans out an alert to every channel attached to the project.
// Each channel sends in its own goroutine so a slow SMTP server won't
// delay Slack/Telegram.
func (n *Notifier) Notify(ctx context.Context, projectID string, ev Event) {
	if !n.allowFire(projectID + ":" + ev.Issue.ID + ":" + ev.Reason) {
		return
	}

	var channelIDsJSON, projectName string
	err := n.db.QueryRowContext(ctx, `
		SELECT notification_channel_ids, name FROM projects WHERE id = ?`,
		projectID).Scan(&channelIDsJSON, &projectName)
	if err != nil {
		log.Printf("[notifier] project lookup: %v", err)
		return
	}
	ev.ProjectName = projectName

	var channelIDs []string
	_ = json.Unmarshal([]byte(channelIDsJSON), &channelIDs)
	if len(channelIDs) == 0 {
		return
	}

	channels := n.loadChannels(ctx, channelIDs)
	var wg sync.WaitGroup
	for _, ch := range channels {
		if !ch.IsActive {
			continue
		}
		wg.Add(1)
		go func(c models.NotificationChannel) {
			defer wg.Done()
			sendCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
			defer cancel()
			if err := n.send(sendCtx, c, ev); err != nil {
				log.Printf("[notifier] %s/%s failed: %v", c.Type, c.Name, err)
			}
		}(ch)
	}
	wg.Wait()
}

func (n *Notifier) allowFire(key string) bool {
	n.mu.Lock()
	defer n.mu.Unlock()
	now := time.Now()
	if last, ok := n.lastFiredAt[key]; ok && now.Sub(last) < 5*time.Minute {
		return false
	}
	n.lastFiredAt[key] = now
	return true
}

func (n *Notifier) loadChannels(ctx context.Context, ids []string) []models.NotificationChannel {
	placeholders := strings.TrimRight(strings.Repeat("?,", len(ids)), ",")
	args := make([]any, 0, len(ids))
	for _, id := range ids {
		args = append(args, id)
	}
	rows, err := n.db.QueryContext(ctx, `
		SELECT id, user_id, name, type, config, is_active, created_at
		FROM notification_channels WHERE id IN (`+placeholders+`)`, args...)
	if err != nil {
		log.Printf("[notifier] load channels: %v", err)
		return nil
	}
	defer rows.Close()
	var out []models.NotificationChannel
	for rows.Next() {
		var c models.NotificationChannel
		var cfg string
		var active int
		if err := rows.Scan(&c.ID, &c.UserID, &c.Name, &c.Type, &cfg, &active, &c.CreatedAt); err != nil {
			continue
		}
		c.IsActive = active == 1
		_ = json.Unmarshal([]byte(cfg), &c.Config)
		out = append(out, c)
	}
	return out
}

func (n *Notifier) send(ctx context.Context, ch models.NotificationChannel, ev Event) error {
	switch ch.Type {
	case "email":
		return n.sendEmail(ch.Config, ev)
	case "slack":
		return sendSlack(ctx, ch.Config, ev)
	case "telegram":
		return sendTelegram(ctx, ch.Config, ev)
	case "webhook":
		return sendWebhook(ctx, ch.Config, ev)
	default:
		return errors.New("unknown channel type: " + ch.Type)
	}
}

func (n *Notifier) sendEmail(cfg map[string]any, ev Event) error {
	if n.cfg.SMTPHost == "" {
		return errors.New("SMTP not configured")
	}
	to, _ := cfg["to"].(string)
	if to == "" {
		return errors.New("email channel missing 'to'")
	}
	subject := subjectFor(ev)
	body := plainBody(ev)
	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=\"utf-8\"\r\n\r\n%s",
		n.cfg.SMTPFrom, to, subject, body)

	addr := fmt.Sprintf("%s:%d", n.cfg.SMTPHost, n.cfg.SMTPPort)
	var auth smtp.Auth
	if n.cfg.SMTPUser != "" {
		auth = smtp.PlainAuth("", n.cfg.SMTPUser, n.cfg.SMTPPass, n.cfg.SMTPHost)
	}
	from := extractEmail(n.cfg.SMTPFrom)
	return smtp.SendMail(addr, auth, from, []string{to}, []byte(msg))
}

func sendSlack(ctx context.Context, cfg map[string]any, ev Event) error {
	url, _ := cfg["webhook_url"].(string)
	if url == "" {
		return errors.New("slack channel missing webhook_url")
	}
	color := "#dc2626"
	if ev.Reason == "burst" {
		color = "#f59e0b"
	}
	payload := map[string]any{
		"text": fmt.Sprintf("🚨 %s · %s", ev.ProjectName, subjectFor(ev)),
		"attachments": []map[string]any{{
			"color": color,
			"fields": []map[string]any{
				{"title": "Project", "value": ev.ProjectName, "short": true},
				{"title": "Reason", "value": prettyReason(ev.Reason), "short": true},
				{"title": "Culprit", "value": ev.Issue.Culprit, "short": false},
				{"title": "Events seen", "value": fmt.Sprintf("%d", ev.Issue.EventCount), "short": true},
			},
			"footer": "Sentinel",
			"ts":     time.Now().Unix(),
		}},
	}
	return postJSON(ctx, url, payload, nil)
}

func sendTelegram(ctx context.Context, cfg map[string]any, ev Event) error {
	token, _ := cfg["bot_token"].(string)
	chatID, _ := cfg["chat_id"].(string)
	if token == "" || chatID == "" {
		return errors.New("telegram channel needs bot_token and chat_id")
	}
	text := fmt.Sprintf("🚨 *%s*\n\n*%s*\n\nProject: `%s`\nReason: %s\nCulprit: `%s`\nEvents: %d",
		escMD(subjectFor(ev)),
		escMD(ev.Issue.Title),
		escMD(ev.ProjectName),
		prettyReason(ev.Reason),
		escMD(ev.Issue.Culprit),
		ev.Issue.EventCount,
	)
	url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", token)
	return postJSON(ctx, url, map[string]any{
		"chat_id":    chatID,
		"text":       text,
		"parse_mode": "Markdown",
	}, nil)
}

func sendWebhook(ctx context.Context, cfg map[string]any, ev Event) error {
	url, _ := cfg["url"].(string)
	if url == "" {
		return errors.New("webhook channel missing url")
	}
	headers := map[string]string{}
	if secret, ok := cfg["secret"].(string); ok && secret != "" {
		headers["X-Sentinel-Secret"] = secret
	}
	return postJSON(ctx, url, map[string]any{
		"project_id":   ev.ProjectID,
		"project_name": ev.ProjectName,
		"reason":       ev.Reason,
		"issue":        ev.Issue,
		"at":           time.Now().UTC(),
	}, headers)
}

func postJSON(ctx context.Context, url string, payload any, headers map[string]string) error {
	body, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "Sentinel/1.0")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("%d: %s", resp.StatusCode, string(b))
	}
	return nil
}

// ---- formatting helpers ----

func subjectFor(ev Event) string {
	prefix := "[NEW]"
	if ev.Reason == "burst" {
		prefix = "[BURST]"
	}
	return fmt.Sprintf("%s %s", prefix, ev.Issue.Title)
}

func plainBody(ev Event) string {
	return fmt.Sprintf(
		"Project: %s\nReason: %s\nLevel: %s\n\nTitle: %s\nCulprit: %s\nEvents: %d\nFirst seen: %s\nLast seen: %s\n",
		ev.ProjectName, prettyReason(ev.Reason), ev.Issue.Level,
		ev.Issue.Title, ev.Issue.Culprit, ev.Issue.EventCount,
		ev.Issue.FirstSeen.Format(time.RFC3339),
		ev.Issue.LastSeen.Format(time.RFC3339),
	)
}

func prettyReason(r string) string {
	switch r {
	case "new_issue":
		return "New issue"
	case "burst":
		return "Error burst detected"
	default:
		return r
	}
}

func extractEmail(s string) string {
	if i := strings.LastIndex(s, "<"); i >= 0 {
		if j := strings.LastIndex(s, ">"); j > i {
			return strings.TrimSpace(s[i+1 : j])
		}
	}
	return strings.TrimSpace(s)
}

func escMD(s string) string {
	return strings.NewReplacer("_", "\\_", "*", "\\*", "`", "\\`", "[", "\\[").Replace(s)
}
