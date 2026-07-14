# MASTER BUILD PROMPT — Paste this into Anti Gravity

You are building **SecureCI**, a production-grade supply chain security platform for CI/CD pipelines. Read `02_PRD.md`, `03_ARCHITECTURE.md`, and `04_ROADMAP.md` in this repo before writing any code — they are the source of truth for scope, stack, and sequencing. Do not deviate from the tech stack specified in `03_ARCHITECTURE.md` unless a library is deprecated/broken, in which case pick the closest actively-maintained equivalent and note the substitution in `DECISIONS.md`.

## Non-negotiable ground rules

1. **Build in the phase order defined in `04_ROADMAP.md`.** Do not skip ahead to the dashboard before the runner orchestrator and provenance signing actually work end-to-end against a real GitHub repo. Each phase must be independently runnable and demoable before you move to the next.
2. **No mocked core logic.** Sigstore signing, OPA policy evaluation, dependency hash verification, and GitHub Actions integration must be real calls to real services/libraries — never stubbed, faked, or hardcoded to "always pass." If something can't be made real (e.g. no API key yet), stop and ask me instead of faking it.
3. **Every phase ends with a working demo script.** After each phase, produce a `demo_phaseN.md` describing exact commands I can run to see it work, and what output proves it's real (e.g. "run `cosign verify` on the generated artifact and it must show a valid signature from this run's Fulcio certificate").
4. **Create a `DECISIONS.md` log.** Any time you deviate from the architecture doc, add a package not listed, or make an assumption because I wasn't available to ask, log it there with a one-line reason. I will review this file, not scroll through chat history.
5. **Create a `PROGRESS.md` checklist** mirroring the roadmap phases, and check items off as completed. Keep this current — don't let it drift from actual state.
6. **Write tests as you go, not at the end.** Each subsystem (runner orchestrator, provenance generator, dependency verifier, policy engine) needs unit tests plus one integration test that exercises it against something real (a real Docker container, a real signed attestation, a real OPA policy file).
7. **Security defaults, not afterthoughts.** No long-lived credentials anywhere in code or config. Use short-lived tokens / OIDC exchange as described in the architecture doc from day one, not "we'll harden it later."
8. **Ask me only for things you cannot infer or generate yourself:**
   - API keys / account creation (GitHub App credentials, cloud provider credentials if used)
   - Business/product decisions not covered in the PRD (e.g. "should failed builds email me or just log")
   - Anything requiring a judgment call with real security tradeoffs (e.g. how strict the admission gate should be by default)

   Do NOT ask me about: syntax errors, which npm/go package to use for a solved problem, file structure, naming conventions, standard error handling, or anything answerable by reading the architecture doc. Just make a sensible decision and log it in `DECISIONS.md`.

## What "done" means for each phase

A phase is NOT done when the code compiles. It is done when:
- The demo script in `demo_phaseN.md` runs successfully against real infrastructure (a real repo, a real container, a real signature)
- Tests pass
- `PROGRESS.md` is updated
- You've told me in plain language what to manually verify and what the expected result looks like

## Output style

- Prefer Go for backend/orchestration services (per `03_ARCHITECTURE.md`), Node/React for the dashboard only.
- Structure the repo exactly as laid out in `03_ARCHITECTURE.md`'s directory tree.
- Write commit-sized increments, not one giant unreviewable diff per phase.
- Comment only where logic is non-obvious (security/crypto code especially) — don't narrate obvious code.

## Start here

1. Confirm you've read all three docs and summarize back to me in 5 bullet points what Phase 1 will deliver, before writing any code.
2. Then begin Phase 1 exactly as scoped in `04_ROADMAP.md`.
