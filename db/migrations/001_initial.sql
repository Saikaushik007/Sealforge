-- Migration 001: initial schema
-- Applied automatically by Postgres on first docker-compose up

CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE IF NOT EXISTS builds (
  id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  repo         TEXT NOT NULL,
  commit_sha   TEXT NOT NULL,
  runner_id    TEXT NOT NULL,           -- ephemeral runner name (sealforge-ephemeral-<jobID>)
  started_at   TIMESTAMPTZ DEFAULT now(),
  finished_at  TIMESTAMPTZ,
  status       TEXT CHECK (status IN (
                 'pending',
                 'running',
                 'passed',
                 'failed_dependency',
                 'failed_build'
               )),
  artifact_hash TEXT                    -- SHA-256 of build output; set in Phase 3
);

CREATE TABLE IF NOT EXISTS attestations (
  id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  build_id          UUID REFERENCES builds(id) ON DELETE CASCADE,
  attestation_json  JSONB NOT NULL,
  signature         TEXT NOT NULL,
  rekor_log_index   TEXT,               -- Rekor transparency log entry; set in Phase 3
  created_at        TIMESTAMPTZ DEFAULT now()
);

CREATE TABLE IF NOT EXISTS deployment_decisions (
  id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  build_id     UUID REFERENCES builds(id) ON DELETE CASCADE,
  decision     TEXT CHECK (decision IN ('allowed', 'blocked')),
  reason       TEXT,
  evaluated_at TIMESTAMPTZ DEFAULT now()
);

-- Indexes for dashboard queries (Phase 5)
CREATE INDEX IF NOT EXISTS idx_builds_repo        ON builds(repo);
CREATE INDEX IF NOT EXISTS idx_builds_status      ON builds(status);
CREATE INDEX IF NOT EXISTS idx_builds_started_at  ON builds(started_at DESC);
