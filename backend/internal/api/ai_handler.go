package api

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sentinel/backend/internal/ai"
)

// POST /api/issues/:id/explain — runs the AI explanation and caches it on
// the issue row so subsequent loads are instant (and don't burn tokens).
// Pass ?force=true to regenerate.
func (s *Server) handleExplainIssue(c *gin.Context) {
	if s.ai == nil || !s.ai.Enabled() {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "AI is not configured on this server (set ANTHROPIC_API_KEY).",
		})
		return
	}
	uid := currentUserID(c)
	iss, err := loadIssue(s.db, c.Param("id"), uid)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "issue not found"})
		return
	}

	force := c.Query("force") == "true"
	if !force && iss.AIExplanation != "" {
		c.JSON(http.StatusOK, gin.H{
			"summary":      "",
			"diagnosis":    iss.AIExplanation,
			"suggestion":   iss.AISuggestion,
			"generated_at": iss.AIGeneratedAt,
			"cached":       true,
		})
		return
	}

	latest, err := loadLatestEventForIssue(s.db, iss.ID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "no events to analyze yet"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 45*time.Second)
	defer cancel()

	exp, err := s.ai.Explain(ctx, iss, latest)
	if err != nil {
		if err == ai.ErrNotConfigured {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}

	now := time.Now().UTC()
	_, _ = s.db.Exec(`
		UPDATE issues SET ai_explanation = ?, ai_suggestion = ?, ai_generated_at = ? WHERE id = ?`,
		exp.Diagnosis, exp.Suggestion, now, iss.ID)

	c.JSON(http.StatusOK, gin.H{
		"summary":      exp.Summary,
		"diagnosis":    exp.Diagnosis,
		"suggestion":   exp.Suggestion,
		"generated_at": now,
		"cached":       false,
	})
}
