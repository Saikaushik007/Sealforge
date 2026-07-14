package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"sync"

	"github.com/Saikaushik007/sealforge/orchestrator/internal/config"
	"github.com/Saikaushik007/sealforge/orchestrator/internal/credentials"
	"github.com/Saikaushik007/sealforge/orchestrator/internal/db"
	gh "github.com/Saikaushik007/sealforge/orchestrator/internal/github"
	"github.com/Saikaushik007/sealforge/orchestrator/internal/runner"
)

// jobState maps GitHub job IDs to the container ID and build UUID spawned for that job.
// Protected by mu; both maps are written together and deleted together on completion.
type jobState struct {
	mu          sync.Mutex
	containers  map[int64]string // jobID → containerID
	buildIDs    map[int64]string // jobID → postgres build UUID
}

func newJobState() *jobState {
	return &jobState{
		containers: make(map[int64]string),
		buildIDs:   make(map[int64]string),
	}
}

func (s *jobState) set(jobID int64, containerID, buildID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.containers[jobID] = containerID
	s.buildIDs[jobID] = buildID
}

func (s *jobState) popAndDelete(jobID int64) (containerID, buildID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	containerID = s.containers[jobID]
	buildID = s.buildIDs[jobID]
	delete(s.containers, jobID)
	delete(s.buildIDs, jobID)
	return
}

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("[orchestrator] config error: %v", err)
	}

	store, err := db.New(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("[orchestrator] database error: %v", err)
	}

	ghClient := gh.NewClient(cfg.GithubPAT, cfg.GithubOwner, cfg.GithubRepo)

	runnerMgr, err := runner.NewManager()
	if err != nil {
		log.Fatalf("[orchestrator] docker error: %v", err)
	}

	state := newJobState()

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", healthHandler)
	mux.HandleFunc("/webhook", webhookHandler(cfg, ghClient, runnerMgr, store, state))

	log.Printf("[orchestrator] listening on %s", cfg.ListenAddr)
	if err := http.ListenAndServe(cfg.ListenAddr, mux); err != nil {
		log.Fatalf("[orchestrator] server: %v", err)
	}
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprintln(w, `{"status":"ok","service":"sealforge-orchestrator"}`)
}

func webhookHandler(
	cfg *config.Config,
	ghc *gh.Client,
	mgr *runner.Manager,
	store *db.Store,
	state *jobState,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		event, err := gh.ParseWebhook(r, cfg.WebhookSecret)
		if err != nil {
			log.Printf("[webhook] rejected: %v", err)
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}

		// Respond 202 immediately — GitHub expects a fast response.
		// All real work happens in goroutines.
		w.WriteHeader(http.StatusAccepted)

		ctx := context.Background() // detached: request context will be cancelled after 202
		switch event.Action {
		case "queued":
			go handleQueued(ctx, cfg, event, ghc, mgr, store, state)
		case "completed":
			go handleCompleted(ctx, event, mgr, store, state)
		default:
			log.Printf("[webhook] ignoring action=%q for job %d", event.Action, event.WorkflowJob.ID)
		}
	}
}

// handleQueued is called when GitHub reports a new job is waiting for a runner.
// It fetches a registration token, spawns a container, and records the build in Postgres.
func handleQueued(
	ctx context.Context,
	cfg *config.Config,
	event *gh.WorkflowJobEvent,
	ghc *gh.Client,
	mgr *runner.Manager,
	store *db.Store,
	state *jobState,
) {
	jobID := event.WorkflowJob.ID
	commitSHA := event.WorkflowJob.HeadSHA
	repoURL := event.Repository.HTMLURL
	repoFull := event.Repository.FullName

	log.Printf("[orchestrator] job %d QUEUED (commit=%.8s) — issuing credential", jobID, commitSHA)

	// Fetch a short-lived GitHub runner registration token.
	regToken, err := ghc.GetRegistrationToken(ctx)
	if err != nil {
		log.Printf("[orchestrator] registration token error for job %d: %v", jobID, err)
		return
	}

	// Wrap as a RunnerCredential for audit metadata.
	cred, err := credentials.IssueRunnerCredential(regToken, jobID)
	if err != nil {
		log.Printf("[orchestrator] credential error for job %d: %v", jobID, err)
		return
	}
	log.Printf("[orchestrator] credential issued for job %d (expires %s UTC)", jobID, cred.ExpiresAt.Format("15:04:05"))

	runnerName := fmt.Sprintf("sealforge-ephemeral-%d", jobID)

	// Spin up the Docker container.
	containerID, err := mgr.SpawnRunner(ctx, runner.RunnerConfig{
		Name:    runnerName,
		RepoURL: repoURL,
		Token:   cred.Token,
		JobID:   jobID,
	})
	if err != nil {
		log.Printf("[orchestrator] spawn failed for job %d: %v", jobID, err)
		return
	}

	// Record build in Postgres.
	buildID, err := store.CreateBuild(ctx, repoFull, commitSHA, runnerName)
	if err != nil {
		log.Printf("[orchestrator] db error for job %d: %v", jobID, err)
		// Continue — don't abort the runner just because DB write failed.
	} else {
		log.Printf("[orchestrator] build %s created in DB for job %d", buildID, jobID)
	}

	state.set(jobID, containerID, buildID)
}

// handleCompleted tears down the container and finalises the build record.
func handleCompleted(
	ctx context.Context,
	event *gh.WorkflowJobEvent,
	mgr *runner.Manager,
	store *db.Store,
	state *jobState,
) {
	jobID := event.WorkflowJob.ID
	conclusion := event.WorkflowJob.Conclusion // "success" | "failure" | "cancelled"

	containerID, buildID := state.popAndDelete(jobID)

	log.Printf("[orchestrator] job %d COMPLETED (conclusion=%s) — tearing down", jobID, conclusion)

	if containerID != "" {
		if err := mgr.TeardownRunner(ctx, containerID); err != nil {
			log.Printf("[orchestrator] teardown error for job %d: %v", jobID, err)
		}
	} else {
		log.Printf("[orchestrator] no container registered for job %d (already self-exited)", jobID)
	}

	if buildID != "" {
		status := "passed"
		if conclusion == "failure" {
			status = "failed_build"
		}
		if err := store.UpdateBuildStatus(ctx, buildID, status, ""); err != nil {
			log.Printf("[orchestrator] db update error for job %d: %v", jobID, err)
		} else {
			log.Printf("[orchestrator] build %s → status=%s", buildID, status)
		}
	}
}
