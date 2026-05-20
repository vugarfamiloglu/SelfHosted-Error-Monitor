package api

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sentinel/backend/internal/models"
)

type projectReq struct {
	Name                   string   `json:"name" binding:"required"`
	Slug                   string   `json:"slug"`
	Platform               string   `json:"platform"`
	NotificationChannelIDs []string `json:"notification_channel_ids"`
}

var slugRe = regexp.MustCompile(`[^a-z0-9-]+`)

func normalizeSlug(name string) string {
	s := strings.ToLower(strings.TrimSpace(name))
	s = strings.ReplaceAll(s, " ", "-")
	s = slugRe.ReplaceAllString(s, "")
	s = strings.Trim(s, "-")
	if s == "" {
		s = "project"
	}
	return s
}

func newPublicKey() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func (s *Server) handleListProjects(c *gin.Context) {
	uid := currentUserID(c)
	rows, err := s.db.Query(`
		SELECT id, user_id, name, slug, platform, public_key, notification_channel_ids, created_at
		FROM projects WHERE user_id = ? ORDER BY created_at DESC`, uid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Drain all rows first, THEN close, THEN enrich. enrichProject runs more
	// queries against the same single SQLite connection; doing them while
	// `rows` is still open would deadlock (Open conns is capped at 1 in db.go).
	out := make([]models.Project, 0)
	for rows.Next() {
		var p models.Project
		var channels string
		if err := rows.Scan(&p.ID, &p.UserID, &p.Name, &p.Slug, &p.Platform,
			&p.PublicKey, &channels, &p.CreatedAt); err != nil {
			continue
		}
		_ = json.Unmarshal([]byte(channels), &p.NotificationChannelIDs)
		out = append(out, p)
	}
	rows.Close()

	for i := range out {
		enrichProject(s.db, &out[i])
	}
	c.JSON(http.StatusOK, out)
}

func (s *Server) handleCreateProject(c *gin.Context) {
	var req projectReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.Platform == "" {
		req.Platform = "javascript"
	}
	if req.Slug == "" {
		req.Slug = normalizeSlug(req.Name)
	} else {
		req.Slug = normalizeSlug(req.Slug)
	}
	if req.NotificationChannelIDs == nil {
		req.NotificationChannelIDs = []string{}
	}

	channelsJSON, _ := json.Marshal(req.NotificationChannelIDs)
	p := models.Project{
		ID:                     uuid.NewString(),
		UserID:                 currentUserID(c),
		Name:                   req.Name,
		Slug:                   req.Slug,
		Platform:               req.Platform,
		PublicKey:              newPublicKey(),
		NotificationChannelIDs: req.NotificationChannelIDs,
		CreatedAt:              time.Now().UTC(),
	}
	_, err := s.db.Exec(`
		INSERT INTO projects (id, user_id, name, slug, platform, public_key, notification_channel_ids, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		p.ID, p.UserID, p.Name, p.Slug, p.Platform, p.PublicKey, string(channelsJSON), p.CreatedAt)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			c.JSON(http.StatusConflict, gin.H{"error": "slug already exists"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, p)
}

func (s *Server) handleGetProject(c *gin.Context) {
	p, err := loadProject(s.db, c.Param("id"), currentUserID(c))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
		return
	}
	enrichProject(s.db, p)
	c.JSON(http.StatusOK, p)
}

func (s *Server) handleUpdateProject(c *gin.Context) {
	uid := currentUserID(c)
	p, err := loadProject(s.db, c.Param("id"), uid)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
		return
	}
	var req projectReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.Name != "" {
		p.Name = req.Name
	}
	if req.Platform != "" {
		p.Platform = req.Platform
	}
	if req.NotificationChannelIDs != nil {
		p.NotificationChannelIDs = req.NotificationChannelIDs
	}
	channelsJSON, _ := json.Marshal(p.NotificationChannelIDs)
	_, err = s.db.Exec(`
		UPDATE projects SET name=?, platform=?, notification_channel_ids=? WHERE id=? AND user_id=?`,
		p.Name, p.Platform, string(channelsJSON), p.ID, uid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, p)
}

func (s *Server) handleDeleteProject(c *gin.Context) {
	res, err := s.db.Exec(`DELETE FROM projects WHERE id = ? AND user_id = ?`,
		c.Param("id"), currentUserID(c))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
		return
	}
	c.Status(http.StatusNoContent)
}

func (s *Server) handleRotateKey(c *gin.Context) {
	uid := currentUserID(c)
	_, err := loadProject(s.db, c.Param("id"), uid)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
		return
	}
	newKey := newPublicKey()
	_, err = s.db.Exec(`UPDATE projects SET public_key = ? WHERE id = ? AND user_id = ?`,
		newKey, c.Param("id"), uid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"public_key": newKey})
}

func loadProject(db *sql.DB, id, userID string) (*models.Project, error) {
	var p models.Project
	var channels string
	err := db.QueryRow(`
		SELECT id, user_id, name, slug, platform, public_key, notification_channel_ids, created_at
		FROM projects WHERE id = ? AND user_id = ?`, id, userID).Scan(
		&p.ID, &p.UserID, &p.Name, &p.Slug, &p.Platform,
		&p.PublicKey, &channels, &p.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("not found")
		}
		return nil, err
	}
	_ = json.Unmarshal([]byte(channels), &p.NotificationChannelIDs)
	return &p, nil
}

func enrichProject(db *sql.DB, p *models.Project) {
	since := time.Now().UTC().Add(-24 * time.Hour)
	var events, open int
	_ = db.QueryRow(`SELECT COUNT(*) FROM events WHERE project_id = ? AND occurred_at >= ?`,
		p.ID, since).Scan(&events)
	_ = db.QueryRow(`SELECT COUNT(*) FROM issues WHERE project_id = ? AND status = 'unresolved'`,
		p.ID).Scan(&open)
	p.EventsLast24h = &events
	p.OpenIssues = &open
}
