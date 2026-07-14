package github

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strings"
	"testing"
)

// computeSig is a test helper that computes the correct HMAC-SHA256 signature
// for a given body+secret, matching exactly what GitHub sends.
func computeSig(body, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(body))
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

// TestParseWebhook_ValidPayload checks that a well-formed workflow_job payload decodes correctly.
func TestParseWebhook_ValidPayload(t *testing.T) {
	payload := `{
		"action": "queued",
		"workflow_job": {
			"id": 42,
			"run_id": 1,
			"name": "build",
			"status": "queued",
			"head_sha": "abc123def456aabbccdd"
		},
		"repository": {
			"full_name": "Saikaushik007/Sealforge",
			"html_url": "https://github.com/Saikaushik007/Sealforge"
		}
	}`

	req, _ := http.NewRequest(http.MethodPost, "/webhook", strings.NewReader(payload))
	req.Header.Set("X-GitHub-Event", "workflow_job")

	event, err := ParseWebhook(req, "") // empty secret → skip HMAC in unit tests
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if event.Action != "queued" {
		t.Errorf("want action=queued, got %q", event.Action)
	}
	if event.WorkflowJob.ID != 42 {
		t.Errorf("want job ID=42, got %d", event.WorkflowJob.ID)
	}
	if event.Repository.FullName != "Saikaushik007/Sealforge" {
		t.Errorf("wrong repo full name: %q", event.Repository.FullName)
	}
}

// TestParseWebhook_WrongEventType checks that non-workflow_job events are rejected.
func TestParseWebhook_WrongEventType(t *testing.T) {
	req, _ := http.NewRequest(http.MethodPost, "/webhook", strings.NewReader(`{"action":"created"}`))
	req.Header.Set("X-GitHub-Event", "push")

	_, err := ParseWebhook(req, "")
	if err == nil {
		t.Fatal("expected error for wrong event type, got nil")
	}
}

// TestParseWebhook_BadSignature verifies that a wrong HMAC signature is rejected.
func TestParseWebhook_BadSignature(t *testing.T) {
	payload := `{"action":"queued","workflow_job":{},"repository":{}}`
	req, _ := http.NewRequest(http.MethodPost, "/webhook", strings.NewReader(payload))
	req.Header.Set("X-GitHub-Event", "workflow_job")
	req.Header.Set("X-Hub-Signature-256", "sha256=totallywrong")

	_, err := ParseWebhook(req, "mysecret")
	if err == nil {
		t.Fatal("expected error for bad HMAC, got nil")
	}
}

// TestParseWebhook_CorrectSignature verifies that a correctly signed payload is accepted.
func TestParseWebhook_CorrectSignature(t *testing.T) {
	secret := "mysecret"
	payload := `{"action":"queued","workflow_job":{"id":1,"head_sha":"aabbcc"},"repository":{"full_name":"x/y","html_url":"https://github.com/x/y"}}`

	req, _ := http.NewRequest(http.MethodPost, "/webhook", strings.NewReader(payload))
	req.Header.Set("X-GitHub-Event", "workflow_job")
	req.Header.Set("X-Hub-Signature-256", computeSig(payload, secret))

	event, err := ParseWebhook(req, secret)
	if err != nil {
		t.Fatalf("unexpected error with valid signature: %v", err)
	}
	if event.Action != "queued" {
		t.Errorf("want action=queued, got %q", event.Action)
	}
}

// TestParseWebhook_CompletedPayload verifies the conclusion field is decoded on completion events.
func TestParseWebhook_CompletedPayload(t *testing.T) {
	payload := `{
		"action": "completed",
		"workflow_job": {
			"id": 99,
			"run_id": 2,
			"name": "build",
			"status": "completed",
			"conclusion": "failure",
			"head_sha": "deadbeef"
		},
		"repository": {
			"full_name": "Saikaushik007/Sealforge",
			"html_url": "https://github.com/Saikaushik007/Sealforge"
		}
	}`

	req, _ := http.NewRequest(http.MethodPost, "/webhook", strings.NewReader(payload))
	req.Header.Set("X-GitHub-Event", "workflow_job")

	event, err := ParseWebhook(req, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if event.WorkflowJob.Conclusion != "failure" {
		t.Errorf("want conclusion=failure, got %q", event.WorkflowJob.Conclusion)
	}
}
