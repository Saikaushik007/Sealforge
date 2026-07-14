// Package runner manages the lifecycle of ephemeral Docker containers used as
// GitHub Actions self-hosted runners. Each job gets a fresh container; the container
// is destroyed immediately after job completion regardless of outcome.
package runner

import (
	"context"
	"fmt"
	"io"
	"log"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/image"
	"github.com/docker/docker/client"
)

// runnerImage is the base Docker image for ephemeral GitHub Actions runners.
// myoung34/github-runner accepts REPO_URL, RUNNER_TOKEN, RUNNER_NAME, and EPHEMERAL=true,
// registers itself with GitHub on start, runs one job, then self-deregisters and exits.
// See DECISIONS.md D-002.
const runnerImage = "myoung34/github-runner:latest"

// Manager owns the Docker client and spawns/destroys runner containers.
type Manager struct {
	docker *client.Client
}

// NewManager creates a Manager connected to the local Docker daemon via the environment
// (DOCKER_HOST / DOCKER_SOCK or the default /var/run/docker.sock).
func NewManager() (*Manager, error) {
	cli, err := client.NewClientWithOpts(
		client.FromEnv,
		client.WithAPIVersionNegotiation(),
	)
	if err != nil {
		return nil, fmt.Errorf("docker client init: %w", err)
	}
	return &Manager{docker: cli}, nil
}

// RunnerConfig holds everything needed to start one ephemeral runner container.
type RunnerConfig struct {
	Name    string // unique per job — "sealforge-ephemeral-<jobID>"
	RepoURL string // e.g. "https://github.com/Saikaushik007/Sealforge"
	Token   string // short-lived registration token from GitHub API
	JobID   int64  // GitHub Actions job ID — stored as a container label for traceability
}

// SpawnRunner pulls the runner image (if needed), creates a container with the job's
// credentials injected as environment variables, starts it, and returns the container ID.
// The container registers itself with GitHub and starts polling for the job.
func (m *Manager) SpawnRunner(ctx context.Context, cfg RunnerConfig) (string, error) {
	// Pull image — no-op if already present locally.
	out, err := m.docker.ImagePull(ctx, runnerImage, image.PullOptions{})
	if err != nil {
		return "", fmt.Errorf("image pull %s: %w", runnerImage, err)
	}
	// Drain pull output so the pull completes before we proceed.
	io.Copy(io.Discard, out)
	out.Close()

	resp, err := m.docker.ContainerCreate(ctx,
		&container.Config{
			Image: runnerImage,
			Env: []string{
				"REPO_URL=" + cfg.RepoURL,
				"RUNNER_TOKEN=" + cfg.Token,
				"RUNNER_NAME=" + cfg.Name,
				"RUNNER_WORKDIR=/tmp/runner-work",
				// EPHEMERAL=true → runner self-deregisters after one job and exits.
				// This is our primary teardown mechanism; TeardownRunner is a safety net.
				"EPHEMERAL=true",
				// Prevent the runner from auto-updating inside the container.
				"DISABLE_AUTO_UPDATE=true",
			},
			// Label containers so they're identifiable in `docker ps` output.
			Labels: map[string]string{
				"secureci.managed": "true",
				"secureci.job_id":  fmt.Sprintf("%d", cfg.JobID),
			},
		},
		&container.HostConfig{
			// No privileged mode. The runner does not need host-level access.
			// Extend with seccomp/AppArmor profiles before production use.
		},
		nil, nil, cfg.Name,
	)
	if err != nil {
		return "", fmt.Errorf("container create for job %d: %w", cfg.JobID, err)
	}

	if err := m.docker.ContainerStart(ctx, resp.ID, container.StartOptions{}); err != nil {
		// Clean up the created-but-not-started container.
		m.docker.ContainerRemove(ctx, resp.ID, container.RemoveOptions{Force: true})
		return "", fmt.Errorf("container start for job %d: %w", cfg.JobID, err)
	}

	log.Printf("[runner] spawned container %.12s (name=%s) for job %d", resp.ID, cfg.Name, cfg.JobID)
	return resp.ID, nil
}

// TeardownRunner forcibly removes a container by ID.
// Called when the webhook delivers a "completed" event for the job.
// If the container already exited (EPHEMERAL self-teardown), Docker returns a "not found"
// error which we treat as a success — the container is gone either way.
func (m *Manager) TeardownRunner(ctx context.Context, containerID string) error {
	err := m.docker.ContainerRemove(ctx, containerID, container.RemoveOptions{
		Force:         true, // remove even if still running
		RemoveVolumes: true,
	})
	if err != nil {
		// "no such container" means it already self-exited cleanly — that's fine.
		if client.IsErrNotFound(err) {
			log.Printf("[runner] container %.12s already gone (self-exited)", containerID)
			return nil
		}
		return fmt.Errorf("container remove %.12s: %w", containerID, err)
	}
	log.Printf("[runner] destroyed container %.12s", containerID)
	return nil
}
