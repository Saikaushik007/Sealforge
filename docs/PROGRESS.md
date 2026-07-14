# PROGRESS.md — Phase checklist

Updated after every completed phase. If this drifts from actual state, it is wrong — fix it.

---

## Phase 0 — Setup
- [x] Repo scaffolding per `03_ARCHITECTURE.md` directory tree
- [x] `docker-compose.yml` — Postgres + orchestrator
- [x] `db/migrations/001_initial.sql` — schema applied on first `docker-compose up`
- [x] `.env.example` with all required variables documented
- [x] `DECISIONS.md` created
- [x] `PROGRESS.md` created
- [x] `docs/demo_phase0.md` written
- [ ] Sample app repo created on GitHub with CI workflow ← **do this manually**

---

## Phase 1 — Ephemeral Runner Orchestrator
- [x] `orchestrator/internal/config/` — env-based config with validation
- [x] `orchestrator/internal/github/registration.go` — runner registration token API
- [x] `orchestrator/internal/github/webhook.go` — HMAC-validated webhook parser
- [x] `orchestrator/internal/runner/runner.go` — Docker container lifecycle (spawn + teardown)
- [x] `orchestrator/internal/credentials/oidc.go` — RunnerCredential wrapper (Phase 3: full OIDC)
- [x] `orchestrator/internal/db/db.go` — build record CRUD
- [x] `orchestrator/cmd/main.go` — HTTP server, webhook handler, job routing
- [x] `orchestrator/Dockerfile`
- [x] `demo/sample-repo/.github/workflows/ci.yml` — self-hosted runner workflow
- [x] Unit tests: webhook parsing, credential issuance
- [x] `docs/demo_phase1.md`
- [ ] **End-to-end demo verified by you against real GitHub repo** ← manual step

---

## Phase 2 — Dependency Integrity Verifier
- [ ] Not started

## Phase 3 — Provenance Generator + Signing
- [ ] Not started

## Phase 4 — Policy Engine / Admission Gate
- [ ] Not started

## Phase 5 — Dashboard
- [ ] Not started

## Phase 6 — Polish, Tests, Documentation
- [ ] Not started
