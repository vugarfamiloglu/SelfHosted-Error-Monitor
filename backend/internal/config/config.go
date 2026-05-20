package config

import (
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Port              string
	DatabasePath      string
	JWTSecret         string
	JWTTTL            time.Duration
	AllowRegistration bool
	AllowedOrigins    []string

	SMTPHost string
	SMTPPort int
	SMTPUser string
	SMTPPass string
	SMTPFrom string

	AnthropicAPIKey string
	AnthropicModel  string

	EventRetentionDays int
	NewIssueNotify     bool
	BurstThreshold     int
	BurstWindowMinutes int
}

func Load() *Config {
	_ = godotenv.Load()

	cfg := &Config{
		Port:               env("PORT", "9000"),
		DatabasePath:       env("DATABASE_PATH", "./sentinel.db"),
		JWTSecret:          env("JWT_SECRET", "dev-only-secret-please-change-me-now-32chars"),
		JWTTTL:             time.Duration(envInt("JWT_TTL_HOURS", 168)) * time.Hour,
		AllowRegistration:  envBool("ALLOW_REGISTRATION", true),
		AllowedOrigins:     csv(env("ALLOWED_ORIGINS", "http://localhost:3000")),
		SMTPHost:           env("SMTP_HOST", ""),
		SMTPPort:           envInt("SMTP_PORT", 587),
		SMTPUser:           env("SMTP_USER", ""),
		SMTPPass:           env("SMTP_PASS", ""),
		SMTPFrom:           env("SMTP_FROM", "Sentinel <noreply@sentinel.local>"),
		AnthropicAPIKey:    env("ANTHROPIC_API_KEY", ""),
		AnthropicModel:     env("ANTHROPIC_MODEL", "claude-haiku-4-5-20251001"),
		EventRetentionDays: envInt("EVENT_RETENTION_DAYS", 30),
		NewIssueNotify:     envBool("NEW_ISSUE_NOTIFY", true),
		BurstThreshold:     envInt("BURST_THRESHOLD", 10),
		BurstWindowMinutes: envInt("BURST_WINDOW_MINUTES", 10),
	}

	if cfg.JWTSecret == "dev-only-secret-please-change-me-now-32chars" {
		log.Println("[warn] using default JWT secret — set JWT_SECRET in .env for production")
	}
	if cfg.AnthropicAPIKey == "" {
		log.Println("[info] AI explanations disabled (ANTHROPIC_API_KEY not set)")
	}
	return cfg
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func envInt(k string, def int) int {
	if v := os.Getenv(k); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}

func envBool(k string, def bool) bool {
	if v := os.Getenv(k); v != "" {
		return strings.EqualFold(v, "true") || v == "1" || strings.EqualFold(v, "yes")
	}
	return def
}

func csv(s string) []string {
	out := []string{}
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
