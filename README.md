# Sealforge

**CI/CD supply chain security platform** implementing SLSA provenance, Sigstore keyless signing,
ephemeral runner orchestration, and OPA policy-based admission gates.

> Built as a production-grade portfolio project demonstrating real supply chain security tooling —
> not a tutorial demo. Every verification call hits a real service.

---

## Architecture

```
GitHub push → workflow_job webhook
  → Orchestrator: spin up ephemeral Docker container (fresh per job)
  → Container: short-lived OIDC credential, no static secrets
  → Verifier: check dependency lockfile hashes before install (Phase 2)
  → Build executes
  → Provenance Generator: in-toto attestation + cosign keyless sign → Rekor (Phase 3)
  → Admission Gate: OPA policy checks attestation before deploy (Phase 4)
  → Dashboard: full chain-of-custody view with real data (Phase 5)
```

**Stack:** Go (backend) · Docker · Sigstore (cosign + Fulcio + Rekor) · in-toto · OPA/Rego ·
PostgreSQL · React + Tailwind (dashboard)

---

## Standards implemented

| Standard | Where used |
|---|---|
| [SLSA](https://slsa.dev) | Provenance generation (Phase 3) |
| [Sigstore](https://sigstore.dev) | Keyless signing via Fulcio + Rekor (Phase 3) |
| [in-toto](https://in-toto.io) | Attestation format (Phase 3) |
| [OPA](https://openpolicyagent.org) | Policy-as-code admission gate (Phase 4) |

---

## Getting started

### Requirements
- Docker Desktop
- Go 1.22+
- A GitHub PAT (see `.env.example` for required scopes)
- [ngrok](https://ngrok.com) (to expose the webhook endpoint during local dev)

### Quick start

```bash
# 1. Copy and fill in your credentials
cp .env.example .env
# Edit .env — set GITHUB_PAT and GITHUB_WEBHOOK_SECRET

# 2. Start Postgres + orchestrator
docker-compose up -d

# 3. Verify everything is healthy
curl http://localhost:8080/healthz

# 4. Run unit tests
cd orchestrator && go test ./...
```

See `docs/demo_phase0.md` and `docs/demo_phase1.md` for full end-to-end demo instructions.

---

## Repository structure

```
├── orchestrator/     # Go: ephemeral runner lifecycle + webhook server
├── verifier/         # Go: dependency hash verification (Phase 2)
├── provenance/       # Go: in-toto attestation + cosign signing (Phase 3)
├── policy/           # OPA Rego: admission gate rules (Phase 4)
├── dashboard/        # Go API + React frontend (Phase 5)
├── db/migrations/    # Postgres schema
├── demo/             # Sample app + attack scenario scripts
└── docs/             # PRD, architecture, roadmap, decisions, progress
```

---

## Progress

See [`docs/PROGRESS.md`](docs/PROGRESS.md) for the live phase checklist.
See [`docs/DECISIONS.md`](docs/DECISIONS.md) for all architecture deviations.
