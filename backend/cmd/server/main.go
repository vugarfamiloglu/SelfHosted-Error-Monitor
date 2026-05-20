package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/sentinel/backend/internal/ai"
	"github.com/sentinel/backend/internal/api"
	"github.com/sentinel/backend/internal/auth"
	"github.com/sentinel/backend/internal/config"
	"github.com/sentinel/backend/internal/db"
	"github.com/sentinel/backend/internal/ingest"
	"github.com/sentinel/backend/internal/models"
	"github.com/sentinel/backend/internal/notifier"
)

func main() {
	cfg := config.Load()

	database, err := db.Open(cfg.DatabasePath)
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer database.Close()

	authSvc := auth.New(cfg.JWTSecret, cfg.JWTTTL)
	notif := notifier.New(database, cfg)
	aiClient := ai.NewClient(cfg)

	processor := ingest.NewProcessor(database, cfg)

	// Connect ingestion → notifier. Decoupled by a function pointer so
	// processor doesn't import the notifier package directly.
	notifyCtx, cancelNotify := context.WithCancel(context.Background())
	defer cancelNotify()
	if cfg.NewIssueNotify {
		processor.SetNotifyHook(func(projectID string, iss *models.Issue, reason string) {
			notif.Notify(notifyCtx, projectID, notifier.Event{
				ProjectID: projectID,
				Reason:    reason,
				Issue:     iss,
			})
		})
	}

	// Background cleanup of old events.
	cleanupCtx, cancelCleanup := context.WithCancel(context.Background())
	defer cancelCleanup()
	go func() {
		ticker := time.NewTicker(6 * time.Hour)
		defer ticker.Stop()
		// First run on boot.
		_ = processor.CleanupOld(cleanupCtx)
		for {
			select {
			case <-cleanupCtx.Done():
				return
			case <-ticker.C:
				_ = processor.CleanupOld(cleanupCtx)
			}
		}
	}()

	server := api.NewServer(cfg, database, authSvc, processor, aiClient)
	httpServer := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           server.Router(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
	}

	go func() {
		log.Printf("[server] listening on :%s", cfg.Port)
		log.Printf("[server] ingest endpoint: POST http://localhost:%s/api/ingest/<public-key>", cfg.Port)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("http server: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop
	log.Println("[server] shutdown...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	_ = httpServer.Shutdown(shutdownCtx)
	cancelNotify()
	cancelCleanup()
	log.Println("[server] bye")
}
