package github

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// WorkflowJobEvent is the subset of GitHub's workflow_job webhook payload we care about.
type WorkflowJobEvent struct {
	Action      string      `json:"action"`       // "queued" | "in_progress" | "completed"
	WorkflowJob WorkflowJob `json:"workflow_job"`
	Repository  Repository  `json:"repository"`
}

// WorkflowJob contains job-level metadata from the webhook.
type WorkflowJob struct {
	ID         int64  `json:"id"`
	RunID      int64  `json:"run_id"`
	Name       string `json:"name"`
	Status     string `json:"status"`      // "queued" | "in_progress" | "completed"
	Conclusion string `json:"conclusion"`  // "success" | "failure" | "cancelled" (when completed)
	HeadSHA    string `json:"head_sha"`
	RunnerID   int64  `json:"runner_id"`
	RunnerName string `json:"runner_name"`
}

// Repository contains repo metadata from the webhook.
type Repository struct {
	FullName string `json:"full_name"` // e.g. "Saikaushik007/Sealforge"
	HTMLURL  string `json:"html_url"`  // e.g. "https://github.com/Saikaushik007/Sealforge"
}

// ParseWebhook reads the request body, validates the HMAC-SHA256 signature (if secret is set),
// checks the event type header, and returns a decoded WorkflowJobEvent.
// Returns an error for any bad signature, wrong event type, or malformed JSON.
func ParseWebhook(r *http.Request, secret string) (*WorkflowJobEvent, error) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, fmt.Errorf("webhook: read body: %w", err)
	}
	defer r.Body.Close()

	// Validate signature when a webhook secret is configured.
	// Skip validation only in local dev (empty secret) — never in production.
	if secret != "" {
		sig := r.Header.Get("X-Hub-Signature-256")
		if !validateHMAC(body, sig, secret) {
			return nil, fmt.Errorf("webhook: invalid HMAC signature — check GITHUB_WEBHOOK_SECRET")
		}
	}

	eventType := r.Header.Get("X-GitHub-Event")
	if eventType != "workflow_job" {
		return nil, fmt.Errorf("webhook: unexpected event %q (only workflow_job is handled)", eventType)
	}

	var event WorkflowJobEvent
	if err := json.Unmarshal(body, &event); err != nil {
		return nil, fmt.Errorf("webhook: unmarshal: %w", err)
	}
	return &event, nil
}

// validateHMAC computes HMAC-SHA256 of body with secret and compares to the
// "sha256=<hex>" value in sig using a constant-time comparison.
func validateHMAC(body []byte, sig, secret string) bool {
	const prefix = "sha256="
	if len(sig) <= len(prefix) {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	expected := prefix + hex.EncodeToString(mac.Sum(nil))
	// hmac.Equal does constant-time comparison to prevent timing attacks.
	return hmac.Equal([]byte(sig), []byte(expected))
}
