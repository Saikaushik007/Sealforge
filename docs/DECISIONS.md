# DECISIONS.md — Architecture deviation log

> Every time a choice deviates from `03_ARCHITECTURE.md`, a package not listed there is added,
> or an assumption is made without asking, it is logged here.
> Review this file, not chat history.

---

## D-001 — Phase 1 "OIDC credentials" means GitHub runner registration tokens, not full OIDC exchange

**Date:** 2026-07-08
**Context:** `03_ARCHITECTURE.md` specifies short-lived OIDC token exchange for runner credentials.
**Decision:** In Phase 1, the "short-lived credential" is GitHub's runner registration token
(issued via `POST /repos/{owner}/{repo}/actions/runners/registration-token`). This token:
- Is already short-lived (1 hour TTL).
- Is scoped only to runner registration, not to any cloud resource.
- Is issued per-job and never stored.

The full OIDC token exchange (where GitHub Actions' built-in OIDC provider issues a JWT to the
runner, which is then exchanged for a Sigstore/Fulcio short-lived signing certificate) is deferred
to **Phase 3** where it is actually needed for cosign keyless signing.

**Impact:** No security regression — registration tokens are already ephemeral. Phase 3 will
extend `internal/credentials/` to the full OIDC flow.

---

## D-002 — Runner container image: `myoung34/github-runner`

**Date:** 2026-07-08
**Context:** `03_ARCHITECTURE.md` specifies Docker containers for ephemeral runners but does not
name a base image.
**Decision:** Using `myoung34/github-runner:latest` — the most widely adopted community image for
running GitHub Actions self-hosted runners in Docker. It accepts `REPO_URL`, `RUNNER_TOKEN`,
`RUNNER_NAME`, and `EPHEMERAL=true` as environment variables, handles runner registration on
startup, and self-deregisters after one job when `EPHEMERAL=true`.
**Alternatives considered:** Building a custom image from GitHub's runner tarball — unnecessary
complexity for Phase 1; can substitute later if needed.

---

## D-003 — PostgreSQL driver: `github.com/lib/pq`

**Date:** 2026-07-08
**Context:** `03_ARCHITECTURE.md` specifies PostgreSQL but does not name a Go driver.
**Decision:** Using `github.com/lib/pq` (the standard `database/sql`-compatible Postgres driver).
`pgx` is a valid alternative with better performance, but `lib/pq` keeps the code simpler for
Phase 1 and can be swapped later without changing business logic.

---
