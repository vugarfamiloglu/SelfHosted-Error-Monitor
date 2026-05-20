package api

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sentinel/backend/internal/models"
)

func (s *Server) handleListIssues(c *gin.Context) {
	uid := currentUserID(c)

	projectID := c.Query("project")
	status := c.Query("status") // unresolved | resolved | ignored | ""
	q := c.Query("q")
	limit := 50
	if v := c.Query("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 200 {
			limit = n
		}
	}

	query := `SELECT i.id, i.project_id, p.name, i.fingerprint, i.title, i.culprit, i.level, i.platform,
		             i.status, i.event_count, i.user_count, i.first_seen, i.last_seen,
		             i.ai_explanation, i.ai_suggestion, i.ai_generated_at
		      FROM issues i JOIN projects p ON p.id = i.project_id
		      WHERE p.user_id = ?`
	args := []any{uid}
	if projectID != "" {
		query += ` AND i.project_id = ?`
		args = append(args, projectID)
	}
	if status != "" {
		query += ` AND i.status = ?`
		args = append(args, status)
	}
	if q != "" {
		query += ` AND (i.title LIKE ? OR i.culprit LIKE ?)`
		needle := "%" + q + "%"
		args = append(args, needle, needle)
	}
	query += ` ORDER BY i.last_seen DESC LIMIT ?`
	args = append(args, limit)

	rows, err := s.db.Query(query, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	out := make([]models.Issue, 0)
	for rows.Next() {
		var iss models.Issue
		var aiGen sql.NullTime
		if err := rows.Scan(&iss.ID, &iss.ProjectID, &iss.ProjectName, &iss.Fingerprint,
			&iss.Title, &iss.Culprit, &iss.Level, &iss.Platform, &iss.Status,
			&iss.EventCount, &iss.UserCount, &iss.FirstSeen, &iss.LastSeen,
			&iss.AIExplanation, &iss.AISuggestion, &aiGen); err != nil {
			continue
		}
		if aiGen.Valid {
			t := aiGen.Time
			iss.AIGeneratedAt = &t
		}
		out = append(out, iss)
	}
	c.JSON(http.StatusOK, out)
}

func (s *Server) handleGetIssue(c *gin.Context) {
	uid := currentUserID(c)
	iss, err := loadIssue(s.db, c.Param("id"), uid)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "issue not found"})
		return
	}
	c.JSON(http.StatusOK, iss)
}

func (s *Server) handleIssueEvents(c *gin.Context) {
	uid := currentUserID(c)
	if _, err := loadIssue(s.db, c.Param("id"), uid); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "issue not found"})
		return
	}
	limit := 20
	if v := c.Query("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 100 {
			limit = n
		}
	}
	rows, err := s.db.Query(`
		SELECT id, project_id, issue_id, fingerprint, platform, release, environment,
		       level, message, exception, stack_trace, breadcrumbs, tags, extra, user_payload,
		       received_at, occurred_at
		FROM events WHERE issue_id = ? ORDER BY occurred_at DESC LIMIT ?`,
		c.Param("id"), limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	out := make([]models.Event, 0)
	for rows.Next() {
		var ev models.Event
		var exc, stack, bc, tags, extra, user string
		if err := rows.Scan(&ev.ID, &ev.ProjectID, &ev.IssueID, &ev.Fingerprint,
			&ev.Platform, &ev.Release, &ev.Environment, &ev.Level, &ev.Message,
			&exc, &stack, &bc, &tags, &extra, &user,
			&ev.ReceivedAt, &ev.OccurredAt); err != nil {
			continue
		}
		_ = json.Unmarshal([]byte(exc), &ev.Exception)
		_ = json.Unmarshal([]byte(stack), &ev.StackTrace)
		_ = json.Unmarshal([]byte(bc), &ev.Breadcrumbs)
		_ = json.Unmarshal([]byte(tags), &ev.Tags)
		_ = json.Unmarshal([]byte(extra), &ev.Extra)
		_ = json.Unmarshal([]byte(user), &ev.User)
		out = append(out, ev)
	}
	c.JSON(http.StatusOK, out)
}

type updateIssueReq struct {
	Status string `json:"status"` // unresolved | resolved | ignored
}

func (s *Server) handleUpdateIssue(c *gin.Context) {
	uid := currentUserID(c)
	iss, err := loadIssue(s.db, c.Param("id"), uid)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "issue not found"})
		return
	}
	var req updateIssueReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.Status != "unresolved" && req.Status != "resolved" && req.Status != "ignored" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "status must be unresolved|resolved|ignored"})
		return
	}
	_, err = s.db.Exec(`UPDATE issues SET status = ? WHERE id = ?`, req.Status, iss.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	iss.Status = req.Status
	c.JSON(http.StatusOK, iss)
}

func loadIssue(db *sql.DB, id, userID string) (*models.Issue, error) {
	var iss models.Issue
	var aiGen sql.NullTime
	err := db.QueryRow(`
		SELECT i.id, i.project_id, p.name, i.fingerprint, i.title, i.culprit, i.level, i.platform,
		       i.status, i.event_count, i.user_count, i.first_seen, i.last_seen,
		       i.ai_explanation, i.ai_suggestion, i.ai_generated_at
		FROM issues i JOIN projects p ON p.id = i.project_id
		WHERE i.id = ? AND p.user_id = ?`, id, userID).Scan(
		&iss.ID, &iss.ProjectID, &iss.ProjectName, &iss.Fingerprint,
		&iss.Title, &iss.Culprit, &iss.Level, &iss.Platform, &iss.Status,
		&iss.EventCount, &iss.UserCount, &iss.FirstSeen, &iss.LastSeen,
		&iss.AIExplanation, &iss.AISuggestion, &aiGen)
	if err != nil {
		return nil, err
	}
	if aiGen.Valid {
		t := aiGen.Time
		iss.AIGeneratedAt = &t
	}
	return &iss, nil
}

// loadLatestEventForIssue is used by the AI handler.
func loadLatestEventForIssue(db *sql.DB, issueID string) (*models.Event, error) {
	var ev models.Event
	var exc, stack, bc, tags, extra, user string
	err := db.QueryRow(`
		SELECT id, project_id, issue_id, fingerprint, platform, release, environment,
		       level, message, exception, stack_trace, breadcrumbs, tags, extra, user_payload,
		       received_at, occurred_at
		FROM events WHERE issue_id = ? ORDER BY occurred_at DESC LIMIT 1`,
		issueID).Scan(&ev.ID, &ev.ProjectID, &ev.IssueID, &ev.Fingerprint,
		&ev.Platform, &ev.Release, &ev.Environment, &ev.Level, &ev.Message,
		&exc, &stack, &bc, &tags, &extra, &user,
		&ev.ReceivedAt, &ev.OccurredAt)
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal([]byte(exc), &ev.Exception)
	_ = json.Unmarshal([]byte(stack), &ev.StackTrace)
	_ = json.Unmarshal([]byte(bc), &ev.Breadcrumbs)
	_ = json.Unmarshal([]byte(tags), &ev.Tags)
	_ = json.Unmarshal([]byte(extra), &ev.Extra)
	_ = json.Unmarshal([]byte(user), &ev.User)
	return &ev, nil
}

// Used by the dashboard timeline.
func eventsBetween(db *sql.DB, userID string, since time.Time) ([]struct {
	Day    string `json:"day"`
	Total  int    `json:"total"`
	Errors int    `json:"errors"`
}, error) {
	rows, err := db.Query(`
		SELECT strftime('%Y-%m-%d', e.occurred_at) AS day,
		       COUNT(*) AS total,
		       SUM(CASE WHEN e.level IN ('error','fatal') THEN 1 ELSE 0 END) AS errors
		FROM events e JOIN projects p ON p.id = e.project_id
		WHERE p.user_id = ? AND e.occurred_at >= ?
		GROUP BY day ORDER BY day ASC`, userID, since)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []struct {
		Day    string `json:"day"`
		Total  int    `json:"total"`
		Errors int    `json:"errors"`
	}
	for rows.Next() {
		var row struct {
			Day    string `json:"day"`
			Total  int    `json:"total"`
			Errors int    `json:"errors"`
		}
		var errs sql.NullInt64
		if err := rows.Scan(&row.Day, &row.Total, &errs); err == nil {
			row.Errors = int(errs.Int64)
			out = append(out, row)
		}
	}
	return out, nil
}
