package api

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type dashboardStats struct {
	TotalProjects     int `json:"total_projects"`
	OpenIssues        int `json:"open_issues"`
	ResolvedIssues    int `json:"resolved_issues"`
	IgnoredIssues     int `json:"ignored_issues"`
	EventsLast24h     int `json:"events_last_24h"`
	EventsLast7Days   int `json:"events_last_7_days"`
	UniqueErrors24h   int `json:"unique_errors_24h"`
}

func (s *Server) handleDashboardStats(c *gin.Context) {
	uid := currentUserID(c)
	st := dashboardStats{}

	_ = s.db.QueryRow(`SELECT COUNT(*) FROM projects WHERE user_id = ?`, uid).Scan(&st.TotalProjects)
	_ = s.db.QueryRow(`
		SELECT COUNT(*) FROM issues i JOIN projects p ON p.id = i.project_id
		WHERE p.user_id = ? AND i.status = 'unresolved'`, uid).Scan(&st.OpenIssues)
	_ = s.db.QueryRow(`
		SELECT COUNT(*) FROM issues i JOIN projects p ON p.id = i.project_id
		WHERE p.user_id = ? AND i.status = 'resolved'`, uid).Scan(&st.ResolvedIssues)
	_ = s.db.QueryRow(`
		SELECT COUNT(*) FROM issues i JOIN projects p ON p.id = i.project_id
		WHERE p.user_id = ? AND i.status = 'ignored'`, uid).Scan(&st.IgnoredIssues)

	since24 := time.Now().UTC().Add(-24 * time.Hour)
	since7 := time.Now().UTC().Add(-7 * 24 * time.Hour)
	_ = s.db.QueryRow(`
		SELECT COUNT(*) FROM events e JOIN projects p ON p.id = e.project_id
		WHERE p.user_id = ? AND e.occurred_at >= ?`, uid, since24).Scan(&st.EventsLast24h)
	_ = s.db.QueryRow(`
		SELECT COUNT(*) FROM events e JOIN projects p ON p.id = e.project_id
		WHERE p.user_id = ? AND e.occurred_at >= ?`, uid, since7).Scan(&st.EventsLast7Days)
	_ = s.db.QueryRow(`
		SELECT COUNT(DISTINCT fingerprint) FROM events e JOIN projects p ON p.id = e.project_id
		WHERE p.user_id = ? AND e.occurred_at >= ?`, uid, since24).Scan(&st.UniqueErrors24h)

	c.JSON(http.StatusOK, st)
}

func (s *Server) handleDashboardTimeline(c *gin.Context) {
	uid := currentUserID(c)
	days := 7
	if v := c.Query("days"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 90 {
			days = n
		}
	}
	since := time.Now().UTC().Add(-time.Duration(days) * 24 * time.Hour)
	rows, err := eventsBetween(s.db, uid, since)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, rows)
}
