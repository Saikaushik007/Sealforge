# demo_phase1.md — Phase 1 Demo: Ephemeral Runner Orchestrator

## What this proves
- A GitHub Actions job triggers the orchestrator via webhook.
- A fresh Docker container is spun up per job (different container ID every run).
- The container registers itself as a self-hosted runner, runs the job, and self-deregisters.
- The orchestrator tears down the container on job completion.
- `docker ps` shows nothing lingering after the job finishes.
- A build record is written to Postgres.

---

## Prerequisites
- Phase 0 complete (Postgres running, schema applied).
- Docker Desktop running.
- `.env` file with real `GITHUB_PAT` and `GITHUB_WEBHOOK_SECRET` filled in.
- A public HTTPS URL pointing to `localhost:8080/webhook` (use [ngrok](https://ngrok.com) — see Step 1).
- The `demo/sample-repo/.github/workflows/ci.yml` file committed to your `Sealforge` GitHub repo
  and the workflow set to `runs-on: self-hosted`.

---

## Steps

### 1. Expose the orchestrator to GitHub via ngrok
Open a separate terminal and run:
```bash
ngrok http 8080
```
Note the `https://<random>.ngrok-free.app` URL — you'll use this as the webhook URL.

### 2. Configure the GitHub webhook
1. Go to `https://github.com/Saikaushik007/Sealforge/settings/hooks`
2. Click **Add webhook**
3. **Payload URL:** `https://<your-ngrok-url>/webhook`
4. **Content type:** `application/json`
5. **Secret:** same value as `GITHUB_WEBHOOK_SECRET` in your `.env`
6. **Which events?** → Select individual events → check **Workflow jobs** only
7. Click **Add webhook**

### 3. Start the full stack
```bash
cd path/to/Sealforge
docker-compose up -d
```

**Verify the orchestrator is reachable:**
```bash
curl http://localhost:8080/healthz
```
Expected: `{"status":"ok","service":"sealforge-orchestrator"}`

### 4. Watch orchestrator logs in real time
```bash
docker-compose logs -f orchestrator
```
Keep this terminal open.

### 5. Trigger a job
Go to `https://github.com/Saikaushik007/Sealforge/actions` → select **Sealforge Demo CI**
→ click **Run workflow** → **Run workflow**.

### 6. Observe the proof

**In the orchestrator logs**, you will see (within ~5 seconds):
```
[orchestrator] job <ID> QUEUED (commit=<sha>) — issuing credential
[orchestrator] credential issued for job <ID> (expires HH:MM:SS UTC)
[runner] spawned container <containerID> (name=sealforge-ephemeral-<ID>) for job <ID>
[orchestrator] build <uuid> created in DB for job <ID>
```

**In a second terminal**, verify the container is running:
```bash
docker ps --filter "label=secureci.managed=true"
```
Expected: one container named `sealforge-ephemeral-<ID>` listed.

**After the job completes** (~1–2 minutes), you will see in the logs:
```
[orchestrator] job <ID> COMPLETED (conclusion=success) — tearing down
[runner] destroyed container <containerID>
[orchestrator] build <uuid> → status=passed
```

**Verify the container is gone:**
```bash
docker ps --filter "label=secureci.managed=true"
```
Expected: **empty list**.

**Verify the build record in Postgres:**
```bash
docker exec -it sealforge-postgres-1 psql -U secureci -d secureci \
  -c "SELECT id, commit_sha, runner_id, status, started_at, finished_at FROM builds ORDER BY started_at DESC LIMIT 3;"
```
Expected: one row with `status = passed`.

### 7. Prove it's truly ephemeral — run it twice
Trigger the workflow a second time (Step 5 again). After both complete:
```bash
docker exec -it sealforge-postgres-1 psql -U secureci -d secureci \
  -c "SELECT runner_id FROM builds ORDER BY started_at DESC LIMIT 2;"
```
Expected: **two different `runner_id` values** (e.g. `sealforge-ephemeral-11111` and
`sealforge-ephemeral-22222`). Same runner name = same container = NOT ephemeral. Different = ✅.

---

## Unit tests

Run the orchestrator's unit tests (no Docker or GitHub required):
```bash
cd orchestrator
go test ./...
```
Expected:
```
ok  github.com/Saikaushik007/sealforge/orchestrator/internal/credentials
ok  github.com/Saikaushik007/sealforge/orchestrator/internal/github
```

---

## Phase 1 is done when:
- [ ] Unit tests pass
- [ ] Two runs produce two different container IDs in the DB
- [ ] `docker ps` shows nothing after each job completes
- [ ] `PROGRESS.md` updated ← do this manually
