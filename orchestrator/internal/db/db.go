// Package db provides a thin data-access layer over PostgreSQL for the orchestrator.
// It stores build records so the dashboard (Phase 5) can read real data.
package db

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/lib/pq" // registers the postgres driver with database/sql
)

// Store wraps a *sql.DB and exposes build-record operations.
type Store struct {
	db *sql.DB
}

// New opens a connection to Postgres and verifies it with a ping.
// dsn example: "postgres://secureci:secureci@localhost:5432/secureci?sslmode=disable"
func New(dsn string) (*Store, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("db open: %w", err)
	}
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("db ping: %w — is Postgres running? (docker-compose up postgres)", err)
	}
	return &Store{db: db}, nil
}

// CreateBuild inserts a new build row in status "running" and returns its UUID.
func (s *Store) CreateBuild(ctx context.Context, repo, commitSHA, runnerName string) (string, error) {
	const q = `
		INSERT INTO builds (id, repo, commit_sha, runner_id, started_at, status)
		VALUES (gen_random_uuid(), $1, $2, $3, now(), 'running')
		RETURNING id`
	var id string
	if err := s.db.QueryRowContext(ctx, q, repo, commitSHA, runnerName).Scan(&id); err != nil {
		return "", fmt.Errorf("db create build: %w", err)
	}
	return id, nil
}

// UpdateBuildStatus sets the final status and finished_at timestamp for a build.
// artifactHash is set in Phase 3; pass "" for now.
func (s *Store) UpdateBuildStatus(ctx context.Context, buildID, status, artifactHash string) error {
	const q = `
		UPDATE builds
		SET status = $1, finished_at = now(), artifact_hash = NULLIF($2, '')
		WHERE id = $3`
	_, err := s.db.ExecContext(ctx, q, status, artifactHash, buildID)
	if err != nil {
		return fmt.Errorf("db update build %s: %w", buildID, err)
	}
	return nil
}

// GetBuildByRunnerName finds the active (running) build record for a given runner name.
// Returns ("", nil) if no matching record exists.
func (s *Store) GetBuildByRunnerName(ctx context.Context, runnerName string) (string, error) {
	const q = `SELECT id FROM builds WHERE runner_id = $1 AND status = 'running' LIMIT 1`
	var id string
	err := s.db.QueryRowContext(ctx, q, runnerName).Scan(&id)
	if err == sql.ErrNoRows {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("db get build by runner: %w", err)
	}
	return id, nil
}
