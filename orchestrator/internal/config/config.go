package config

import (
	"fmt"
	"os"
)

// Config holds all runtime configuration loaded from environment variables.
// Never store secrets in source — use .env locally (see .env.example).
type Config struct {
	GithubPAT     string
	GithubOwner   string
	GithubRepo    string
	WebhookSecret string
	DatabaseURL   string
	ListenAddr    string
}

// Load reads config from environment. Returns an error if any required value is missing.
func Load() (*Config, error) {
	cfg := &Config{
		GithubPAT:     os.Getenv("GITHUB_PAT"),
		GithubOwner:   envOrDefault("GITHUB_OWNER", "Saikaushik007"),
		GithubRepo:    envOrDefault("GITHUB_REPO", "Sealforge"),
		WebhookSecret: os.Getenv("GITHUB_WEBHOOK_SECRET"),
		DatabaseURL:   envOrDefault("DATABASE_URL", "postgres://secureci:secureci@localhost:5432/secureci?sslmode=disable"),
		ListenAddr:    envOrDefault("LISTEN_ADDR", ":8080"),
	}
	if cfg.GithubPAT == "" {
		return nil, fmt.Errorf("GITHUB_PAT is required — copy .env.example to .env and set it")
	}
	return cfg, nil
}

func envOrDefault(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
