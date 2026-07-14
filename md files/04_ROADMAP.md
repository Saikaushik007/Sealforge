# SecureCI — Build Roadmap

Each phase must be fully working and demoable before starting the next. Do not parallelize phases.

## Phase 0 — Setup (few days)
- Repo scaffolding per `03_ARCHITECTURE.md` directory structure.
- Postgres running locally (Docker Compose), migrations applied.
- A real sample app repo created on GitHub (small Node or Go app is fine) to serve as the "protected" pipeline for all future demos.
- Deliverable: `docs/demo_phase0.md` showing `docker-compose up` bringing up Postgres + empty services successfully.

## Phase 1 — Ephemeral Runner Orchestrator (Weeks 1–3)
- Go service that can register a self-hosted GitHub Actions runner inside a fresh Docker container per job trigger.
- Container is destroyed after job completion (success or failure).
- Short-lived OIDC-based credential issuance (no static secrets baked into the container image).
- Deliverable: push a commit to the sample repo → watch a fresh container spin up, run a trivial job (e.g. `echo build`), and get destroyed. Proof: container ID differs every run; `docker ps` shows nothing lingering after job completes.

## Phase 2 — Dependency Integrity Verifier (Weeks 4–6)
- Service that inspects the sample repo's lockfile before install step.
- Known-good hash database (can start as a local JSON/Postgres table you seed, doesn't need to be a live external service initially).
- Integrate as a required step before build proceeds in the Phase 1 pipeline.
- Deliverable: `demo/scenario-a-dependency-attack/` — intentionally tamper with a dependency hash in a test branch, push, and show the build getting blocked with a clear reason logged.

## Phase 3 — Provenance Generator + Signing (Weeks 7–9)
- On successful build (post Phase 2 check), generate in-toto attestation with real build metadata.
- Integrate `cosign` for keyless signing via Fulcio; log to Rekor.
- Store attestation + signature reference in Postgres.
- Deliverable: run `cosign verify-attestation` independently against the produced artifact and show it validates against the real Rekor entry — not a canned example.

## Phase 4 — Policy Engine / Admission Gate (Weeks 10–12)
- Write Rego policies implementing the checks in `02_PRD.md` §4.4.
- Build the deployment gate service that calls OPA before allowing a "deploy" step (deploy can be simulated — e.g. copying artifact to a "deployed/" folder — the important part is the gate logic is real).
- Deliverable: `demo/scenario-b-provenance-tamper/` — manually alter an attestation or attempt to deploy an artifact without one, show OPA blocking it with the specific failed rule named.

## Phase 5 — Dashboard (Weeks 13–15)
- React frontend showing: build list, per-build drill-down (commit → runner → dependency check → attestation → signature status → deployment decision), and a "run scenario A / B" button for live demo.
- Backend API in Go serving real data from Postgres/Rekor — not mock JSON.
- Deliverable: full click-through demo — trigger a normal build (shows green/allowed) and both attack scenarios (shows red/blocked) from the UI.

## Phase 6 — Polish, Tests, Documentation (Week 16)
- Ensure unit + integration test coverage per subsystem (see Master Prompt rule 6).
- Record a demo video walking through: normal build → dependency attack blocked → provenance tamper blocked.
- Finalize `README.md` with setup instructions, architecture diagram, and the specific standards implemented (SLSA, Sigstore, in-toto, OPA) so it reads clearly to a technical reviewer/recruiter.
- Write a short "Threat Model" doc: what SecureCI defends against, what it explicitly doesn't (see PRD out-of-scope), and why those tradeoffs were made — this shows security maturity in interviews.

## Milestone Check-ins (self-review, not just Anti Gravity's job)
At the end of each phase, personally verify the demo doc's steps actually work on a clean checkout — not just "trust the agent." This is the difference between a resume line that survives a technical interview and one that collapses under a follow-up question.
