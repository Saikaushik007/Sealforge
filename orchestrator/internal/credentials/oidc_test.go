package credentials

import (
	"testing"
	"time"
)

func TestIssueRunnerCredential_Valid(t *testing.T) {
	cred, err := IssueRunnerCredential("ghrt_sometoken", 99)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cred.JobID != 99 {
		t.Errorf("want JobID=99, got %d", cred.JobID)
	}
	if cred.Token != "ghrt_sometoken" {
		t.Error("token not stored correctly")
	}
	if cred.ExpiresAt.Before(cred.IssuedAt) {
		t.Error("ExpiresAt must be after IssuedAt")
	}
	// Registration tokens expire in 1 hour.
	expectedTTL := time.Hour
	actualTTL := cred.ExpiresAt.Sub(cred.IssuedAt)
	if actualTTL < expectedTTL-time.Second || actualTTL > expectedTTL+time.Second {
		t.Errorf("expected TTL ~1h, got %v", actualTTL)
	}
}

func TestIssueRunnerCredential_EmptyToken(t *testing.T) {
	_, err := IssueRunnerCredential("", 1)
	if err == nil {
		t.Fatal("expected error for empty token, got nil")
	}
}

func TestRunnerCredential_IsExpired(t *testing.T) {
	// Credential that expired 1 second ago.
	expired := &RunnerCredential{
		IssuedAt:  time.Now().UTC().Add(-2 * time.Hour),
		ExpiresAt: time.Now().UTC().Add(-1 * time.Second),
	}
	if !expired.IsExpired() {
		t.Error("expected IsExpired()=true for past expiry")
	}

	// Credential that expires in the future.
	fresh := &RunnerCredential{
		IssuedAt:  time.Now().UTC(),
		ExpiresAt: time.Now().UTC().Add(time.Hour),
	}
	if fresh.IsExpired() {
		t.Error("expected IsExpired()=false for future expiry")
	}
}
