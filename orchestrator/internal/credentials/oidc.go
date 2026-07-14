// Package credentials handles per-job credential issuance for ephemeral runners.
//
// Phase 1: A RunnerCredential wraps GitHub's runner registration token — already
// short-lived (1h TTL) and scoped only to runner registration.
//
// Phase 3: This package will be extended to the full OIDC exchange flow where the
// GitHub Actions OIDC provider issues a JWT to the runner, which is then exchanged
// for a Sigstore/Fulcio short-lived signing certificate (no private key to manage).
// See DECISIONS.md D-001.
package credentials

import (
	"fmt"
	"time"
)

// RunnerCredential is a short-lived credential bundle issued to one ephemeral runner.
// All fields are logged (except Token) for audit purposes.
type RunnerCredential struct {
	Token     string    // the actual secret — never logged
	IssuedAt  time.Time
	ExpiresAt time.Time
	JobID     int64
}

// IssueRunnerCredential wraps a GitHub registration token as a RunnerCredential,
// recording issuance and expiry times. GitHub registration tokens expire after 1 hour.
func IssueRunnerCredential(token string, jobID int64) (*RunnerCredential, error) {
	if token == "" {
		return nil, fmt.Errorf("credentials: token must not be empty")
	}
	now := time.Now().UTC()
	cred := &RunnerCredential{
		Token:     token,
		IssuedAt:  now,
		ExpiresAt: now.Add(1 * time.Hour),
		JobID:     jobID,
	}
	return cred, nil
}

// IsExpired reports whether this credential is past its expiry time.
func (c *RunnerCredential) IsExpired() bool {
	return time.Now().UTC().After(c.ExpiresAt)
}
