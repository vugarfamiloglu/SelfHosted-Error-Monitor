package api

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sentinel/backend/internal/models"
)

type channelReq struct {
	Name     string         `json:"name" binding:"required"`
	Type     string         `json:"type" binding:"required"`
	Config   map[string]any `json:"config"`
	IsActive *bool          `json:"is_active"`
}

func (s *Server) handleListChannels(c *gin.Context) {
	uid := currentUserID(c)
	rows, err := s.db.Query(`
		SELECT id, user_id, name, type, config, is_active, created_at
		FROM notification_channels WHERE user_id = ? ORDER BY created_at DESC`, uid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()
	out := make([]models.NotificationChannel, 0)
	for rows.Next() {
		var ch models.NotificationChannel
		var cfg string
		var active int
		if err := rows.Scan(&ch.ID, &ch.UserID, &ch.Name, &ch.Type,
			&cfg, &active, &ch.CreatedAt); err == nil {
			ch.IsActive = active == 1
			_ = json.Unmarshal([]byte(cfg), &ch.Config)
			out = append(out, ch)
		}
	}
	c.JSON(http.StatusOK, out)
}

func (s *Server) handleCreateChannel(c *gin.Context) {
	var req channelReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.Config == nil {
		req.Config = map[string]any{}
	}
	cfgJSON, _ := json.Marshal(req.Config)

	ch := models.NotificationChannel{
		ID:        uuid.NewString(),
		UserID:    currentUserID(c),
		Name:      req.Name,
		Type:      req.Type,
		Config:    req.Config,
		IsActive:  req.IsActive == nil || *req.IsActive,
		CreatedAt: time.Now().UTC(),
	}
	active := 0
	if ch.IsActive {
		active = 1
	}
	_, err := s.db.Exec(`
		INSERT INTO notification_channels (id, user_id, name, type, config, is_active, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		ch.ID, ch.UserID, ch.Name, ch.Type, string(cfgJSON), active, ch.CreatedAt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, ch)
}

func (s *Server) handleUpdateChannel(c *gin.Context) {
	uid := currentUserID(c)
	id := c.Param("id")
	var req channelReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.Config == nil {
		req.Config = map[string]any{}
	}
	cfgJSON, _ := json.Marshal(req.Config)
	active := 1
	if req.IsActive != nil && !*req.IsActive {
		active = 0
	}
	res, err := s.db.Exec(`
		UPDATE notification_channels SET name=?, type=?, config=?, is_active=?
		WHERE id=? AND user_id=?`,
		req.Name, req.Type, string(cfgJSON), active, id, uid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "channel not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "updated"})
}

func (s *Server) handleDeleteChannel(c *gin.Context) {
	uid := currentUserID(c)
	res, err := s.db.Exec(`DELETE FROM notification_channels WHERE id = ? AND user_id = ?`,
		c.Param("id"), uid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "channel not found"})
		return
	}
	c.Status(http.StatusNoContent)
}
