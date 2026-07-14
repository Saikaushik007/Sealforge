# demo_phase0.md — Phase 0 Demo: Infrastructure Up

## What this proves
Postgres is running with the correct schema applied. All services can start. No real GitHub
interaction yet — this is the foundation everything else builds on.

---

## Prerequisites
- Docker Desktop running
- `.env` file created from `.env.example` (GITHUB_PAT can be placeholder for this phase)

---

## Steps

### 1. Start Postgres
```bash
cd path/to/Sealforge
docker-compose up postgres -d
```

**Expected output:**
```
[+] Running 1/1
 ✔ Container sealforge-postgres-1  Started
```

### 2. Verify Postgres is healthy
```bash
docker-compose ps postgres
```

**Expected output** (look for `healthy` in the STATUS column):
```
NAME                    STATUS
sealforge-postgres-1    running (healthy)
```

### 3. Verify the schema was applied
```bash
docker exec -it sealforge-postgres-1 psql -U secureci -d secureci -c "\dt"
```

**Expected output** — all three tables must appear:
```
          List of relations
 Schema |         Name         | Type  |  Owner
--------+----------------------+-------+---------
 public | attestations         | table | secureci
 public | builds               | table | secureci
 public | deployment_decisions | table | secureci
(3 rows)
```

### 4. Verify the indexes
```bash
docker exec -it sealforge-postgres-1 psql -U secureci -d secureci -c "\di"
```

**Expected output** — three indexes must appear:
```
idx_builds_repo / idx_builds_started_at / idx_builds_status
```

### 5. Confirm the builds table accepts a test row
```bash
docker exec -it sealforge-postgres-1 psql -U secureci -d secureci -c \
  "INSERT INTO builds (repo, commit_sha, runner_id, status) \
   VALUES ('test/repo', 'abc123', 'runner-1', 'running') RETURNING id, status;"
```

**Expected output:**
```
                  id                  | status
--------------------------------------+---------
 <some-uuid>                          | running
(1 row)
```

---

## Phase 0 is done when all 5 steps above produce the expected output on a clean machine.
