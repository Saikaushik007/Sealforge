# SecureCI — Technical Architecture

## 1. Tech Stack (fixed — do not substitute without logging in DECISIONS.md)

| Layer | Choice | Why |
|---|---|---|
| Orchestrator / backend services | Go | Standard for infra tooling; strong concurrency for managing container lifecycles |
| Containers | Docker (Docker Engine API via Go SDK) | Real, inspectable, no exotic dependencies |
| Signing | Sigstore: `cosign`, `fulcio` (keyless cert issuance), `rekor` (transparency log) | Real open-source infra, industry standard, free public instance available |
| Attestation format | in-toto | Pairs natively with Sigstore/cosign |
| Policy engine | Open Policy Agent (OPA) + Rego | Industry standard, decouples policy from app code |
| CI integration | GitHub Actions (self-hosted runner registration API) | Real, testable against real repos |
| Database | PostgreSQL | Attestation records, audit log, dashboard data |
| Dashboard frontend | React + Tailwind | Matches existing skillset |
| Dashboard API | Go (same service or a thin REST/gRPC layer) | Keep one language on backend |

## 2. High-Level Data Flow

```
GitHub push
   → GitHub Actions workflow triggers
   → SecureCI Orchestrator registers an ephemeral self-hosted runner (fresh container)
   → Runner pulls job, requests short-lived OIDC-scoped credentials from Orchestrator
   → Dependency Verifier checks lockfile hashes BEFORE install step runs
        → fail closed if mismatch → job stopped, logged, container destroyed
   → Build executes inside container
   → Provenance Generator builds in-toto attestation (source, builder ID, commands, artifact hash)
   → cosign signs attestation via Fulcio (keyless), logs to Rekor
   → Attestation + signature reference stored in Postgres
   → Container destroyed
   → On deploy trigger: Policy Engine (OPA) evaluates artifact against Rego rules
        → checks: attestation exists, signature valid, builder identity matches, artifact hash matches
        → fail closed if any check fails
   → Dashboard reads Postgres + Rekor to show full chain of custody
```

## 3. Repository Structure

```
secureci/
├── orchestrator/           # Go service: container lifecycle, credential issuance
│   ├── cmd/
│   ├── internal/
│   │   ├── runner/         # ephemeral container spin-up/teardown
│   │   ├── credentials/    # OIDC short-lived token exchange
│   │   └── github/         # GitHub Actions self-hosted runner registration
│   └── go.mod
├── verifier/                # Go service: dependency hash + integrity checks
│   ├── internal/
│   │   ├── hashcheck/
│   │   └── suspicious/      # postinstall script / maintainer-change heuristics
│   └── go.mod
├── provenance/               # Go service: in-toto attestation + cosign signing
│   ├── internal/
│   │   ├── attest/
│   │   └── sign/
│   └── go.mod
├── policy/                   # OPA/Rego policy definitions (NOT hardcoded in app)
│   ├── admission.rego
│   └── tests/
├── dashboard/
│   ├── api/                 # Go REST/gRPC layer serving dashboard data
│   └── web/                 # React + Tailwind frontend
├── db/
│   └── migrations/          # Postgres schema
├── demo/
│   ├── sample-repo/         # the repo SecureCI wraps for demoing
│   ├── scenario-a-dependency-attack/
│   └── scenario-b-provenance-tamper/
├── docs/
│   ├── 02_PRD.md
│   ├── 03_ARCHITECTURE.md
│   ├── 04_ROADMAP.md
│   ├── DECISIONS.md
│   └── PROGRESS.md
└── README.md
```

## 4. Database Schema (initial)

```sql
CREATE TABLE builds (
  id UUID PRIMARY KEY,
  repo TEXT NOT NULL,
  commit_sha TEXT NOT NULL,
  runner_id TEXT NOT NULL,
  started_at TIMESTAMPTZ,
  finished_at TIMESTAMPTZ,
  status TEXT CHECK (status IN ('pending','running','passed','failed_dependency','failed_build')),
  artifact_hash TEXT
);

CREATE TABLE attestations (
  id UUID PRIMARY KEY,
  build_id UUID REFERENCES builds(id),
  attestation_json JSONB NOT NULL,
  signature TEXT NOT NULL,
  rekor_log_index TEXT,
  created_at TIMESTAMPTZ DEFAULT now()
);

CREATE TABLE deployment_decisions (
  id UUID PRIMARY KEY,
  build_id UUID REFERENCES builds(id),
  decision TEXT CHECK (decision IN ('allowed','blocked')),
  reason TEXT,
  evaluated_at TIMESTAMPTZ DEFAULT now()
);
```

## 5. Security Design Notes

- No static long-lived credentials in any runner container. Credentials are issued per-job via short-lived OIDC token exchange and expire immediately after job completion.
- Runner containers run with a restricted seccomp/AppArmor profile — no unnecessary syscalls.
- Attestation signing uses Sigstore's **keyless** signing (Fulcio short-lived cert + OIDC identity, e.g. tied to the GitHub Actions job identity) — no private key material to manage or leak.
- All policy decisions are made in Rego, evaluated by OPA as a separate process/service — application code never hardcodes "allow" logic, so policy can be audited and changed independently.
- Fail-closed everywhere: any missing/ambiguous verification data results in a block, not a pass.

## 6. What Would Change for Real Cloud Deployment (documented, not built)

- Runner containers → Firecracker microVMs or cloud-native ephemeral compute (e.g. AWS Fargate spot tasks) instead of local Docker.
- Rekor/Fulcio could point to the public Sigstore instances (already the case) — no change needed.
- Postgres → managed instance (RDS/Cloud SQL).
- Add horizontal scaling to the orchestrator (currently single-instance is fine for demo).
