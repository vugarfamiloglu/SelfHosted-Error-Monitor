package api

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/sentinel/backend/internal/ai"
	"github.com/sentinel/backend/internal/auth"
	"github.com/sentinel/backend/internal/config"
	"github.com/sentinel/backend/internal/ingest"
)

type Server struct {
	cfg       *config.Config
	db        *sql.DB
	auth      *auth.Service
	processor *ingest.Processor
	ai        *ai.Client
}

func NewServer(cfg *config.Config, db *sql.DB, a *auth.Service, proc *ingest.Processor, aiClient *ai.Client) *Server {
	return &Server{cfg: cfg, db: db, auth: a, processor: proc, ai: aiClient}
}

func (s *Server) Router() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(gin.LoggerWithConfig(gin.LoggerConfig{SkipPaths: []string{"/healthz"}}))

	// CORS for the panel and SDK preflights.
	corsCfg := cors.Config{
		AllowOrigins:     s.cfg.AllowedOrigins,
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}
	// SDKs ping from anywhere, so allow all origins for the ingest route only.
	r.Use(cors.New(corsCfg))

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "time": time.Now().UTC(), "ai_enabled": s.ai != nil && s.ai.Enabled()})
	})

	// --- Public ingest (SDK) ---
	r.OPTIONS("/api/ingest/:key", func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "POST, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type")
		c.Status(http.StatusNoContent)
	})
	r.POST("/api/ingest/:key", func(c *gin.Context) {
		// SDK preflight already accepted any origin; mirror that on the POST.
		c.Header("Access-Control-Allow-Origin", "*")
		s.handleIngest(c)
	})

	// --- Auth ---
	a := r.Group("/api/auth")
	a.POST("/register", s.handleRegister)
	a.POST("/login", s.handleLogin)

	// --- Protected ---
	api := r.Group("/api")
	api.Use(AuthRequired(s.auth))

	api.GET("/me", s.handleMe)

	api.GET("/dashboard/stats", s.handleDashboardStats)
	api.GET("/dashboard/timeline", s.handleDashboardTimeline)

	api.GET("/projects", s.handleListProjects)
	api.POST("/projects", s.handleCreateProject)
	api.GET("/projects/:id", s.handleGetProject)
	api.PATCH("/projects/:id", s.handleUpdateProject)
	api.DELETE("/projects/:id", s.handleDeleteProject)
	api.POST("/projects/:id/rotate-key", s.handleRotateKey)

	api.GET("/issues", s.handleListIssues)
	api.GET("/issues/:id", s.handleGetIssue)
	api.GET("/issues/:id/events", s.handleIssueEvents)
	api.PATCH("/issues/:id", s.handleUpdateIssue)
	api.POST("/issues/:id/explain", s.handleExplainIssue)

	api.GET("/channels", s.handleListChannels)
	api.POST("/channels", s.handleCreateChannel)
	api.PATCH("/channels/:id", s.handleUpdateChannel)
	api.DELETE("/channels/:id", s.handleDeleteChannel)

	return r
}
