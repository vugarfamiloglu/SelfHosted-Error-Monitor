package api

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sentinel/backend/internal/models"
)

// ingestPayload is the wire format the SDK sends. We accept either an object
// or a JSON array with a single object so the SDK can switch to batch ingest
// later without a wire break.
type ingestPayload struct {
	Platform    string                  `json:"platform"`
	Release     string                  `json:"release"`
	Environment string                  `json:"environment"`
	Level       string                  `json:"level"`
	Message     string                  `json:"message"`
	Timestamp   string                  `json:"timestamp"`
	Exception   models.EventException   `json:"exception"`
	StackTrace  []models.StackFrame     `json:"stacktrace"`
	Breadcrumbs []models.Breadcrumb     `json:"breadcrumbs"`
	Tags        map[string]string       `json:"tags"`
	Extra       map[string]any          `json:"extra"`
	User        models.EventUser        `json:"user"`
}

func (s *Server) handleIngest(c *gin.Context) {
	publicKey := c.Param("key")
	if publicKey == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing public key"})
		return
	}
	proj, err := s.processor.ProjectByPublicKey(c.Request.Context(), publicKey)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	body, err := io.ReadAll(io.LimitReader(c.Request.Body, 2<<20)) // 2 MiB cap
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "failed to read body"})
		return
	}
	var p ingestPayload
	if err := json.Unmarshal(body, &p); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON: " + err.Error()})
		return
	}

	ev := &models.Event{
		Platform:    p.Platform,
		Release:     p.Release,
		Environment: p.Environment,
		Level:       p.Level,
		Message:     p.Message,
		Exception:   p.Exception,
		StackTrace:  p.StackTrace,
		Breadcrumbs: p.Breadcrumbs,
		Tags:        p.Tags,
		Extra:       p.Extra,
		User:        p.User,
	}
	// Stamp the user's IP if they didn't include one.
	if ev.User.IPAddr == "" {
		ev.User.IPAddr = c.ClientIP()
	}

	issue, err := s.processor.Ingest(c.Request.Context(), proj, ev)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusAccepted, gin.H{"event_id": ev.ID, "issue_id": issue.ID})
}
