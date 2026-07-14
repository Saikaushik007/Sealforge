# SecureCI — Product Requirements Document

## 1. Problem Statement

Modern CI/CD pipelines are a top attack vector for software supply chain compromise (SolarWinds, the 2024 XZ Utils backdoor, repeated npm/PyPI dependency-confusion and typosquatting attacks). Root causes:

- CI runners hold long-lived, broad-scope credentials.
- Build artifacts carry no cryptographic proof of what source, environment, and steps produced them.
- Dependencies are pulled and trusted without integrity verification against known-good state.
- Deployment gates check "did the build pass," not "can we prove this artifact wasn't tampered with."

Standards exist to fix this (SLSA provenance framework, Sigstore keyless signing, in-toto attestations), but adoption is low because usable, integrated tooling barely exists. SecureCI closes that gap.

## 2. Goal

Build a system that, for any GitHub Actions pipeline:
1. Runs each CI job in a disposable, credential-scoped environment.
2. Verifies dependencies against known-good hashes before build.
3. Generates a cryptographically signed provenance attestation for every build artifact.
4. Blocks deployment of any artifact that fails provenance or dependency verification.
5. Shows the full chain of custody in a dashboard.

## 3. Users / Use Case

Primary demo use case: a sample application repo with a CI pipeline. SecureCI wraps that pipeline. We then simulate two attack scenarios and show SecureCI catching both:
- **Scenario A (dependency attack):** inject a dependency with a tampered/mismatched hash → SecureCI blocks the build before artifact creation.
- **Scenario B (provenance tampering):** attempt to deploy an artifact whose attestation doesn't match its actual build steps/source commit → SecureCI blocks deployment at the admission gate.

## 4. Functional Requirements

### 4.1 Ephemeral Runner Orchestrator
- Spin up a fresh container per CI job.
- Container is destroyed immediately after job completion (pass or fail).
- Container receives short-lived, scoped credentials only (OIDC token exchange), never static long-lived secrets.
- Must integrate with real GitHub Actions (self-hosted runner registration flow).

### 4.2 Dependency Integrity Verifier
- Before install step runs, check package manifest (package-lock.json / requirements.txt / go.sum) against a known-good hash database.
- Flag: hash mismatches, packages transferred to new maintainers recently, packages with suspicious install/postinstall scripts.
- Configurable to fail-closed (block build) or warn-only per project.

### 4.3 Provenance Generator
- On successful build, generate an in-toto attestation containing: source repo + commit SHA, builder identity, build start/end timestamps, exact command(s) executed, hash of resulting artifact.
- Sign attestation using Sigstore (cosign + Fulcio keyless signing).
- Store attestation + signature reference (Rekor transparency log entry) alongside the artifact.

### 4.4 Policy Engine / Admission Gate
- Before deployment, verify: attestation exists, signature is valid, builder identity matches expected CI identity, artifact hash matches attestation.
- Policy rules written in Rego (OPA), not hardcoded in application logic — must be editable without redeploying the app.
- Fail-closed: missing or invalid provenance = deployment blocked by default.

### 4.5 Dashboard
- List of artifacts with pass/fail provenance status.
- Drill-down per artifact: commit → runner instance → dependency check result → attestation → signature status → deployment decision.
- Manual "simulate attack" trigger for demo purposes (re-runs Scenario A / B on demand).

## 5. Non-Functional Requirements
- No long-lived secrets stored in plaintext anywhere (env vars for local dev only, clearly marked as such).
- All core verification logic must run against real cryptographic operations — no shortcuts that "always return true."
- System must be runnable entirely on a single developer machine (Docker Desktop) for demo purposes, but architected so it could run on real cloud infra (document what would change).

## 6. Explicitly Out of Scope (for this build)
- Multi-cloud support (single provider / local Docker is fine).
- Support for CI systems other than GitHub Actions.
- Enterprise auth (SSO/RBAC) — single-user dashboard is fine.
- High-availability / horizontal scaling of the orchestrator.

## 7. Success Criteria (what "the project works" means)
- A real GitHub repo's CI pipeline runs through SecureCI's ephemeral runners.
- A genuinely tampered dependency is caught and blocks the build (not simulated in a test file — actually attempted against the real verifier).
- A genuinely signed attestation is produced and independently verifiable via `cosign verify`.
- A deployment with invalid/missing provenance is genuinely blocked by the OPA policy check.
- Dashboard reflects all of the above with real data, not fixtures.
