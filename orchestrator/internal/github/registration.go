// Package github wraps the GitHub REST API calls needed by the orchestrator:
// fetching runner registration tokens and deleting stale runners.
package github

import (
	"context"
	"fmt"

	"github.com/google/go-github/v62/github"
	"golang.org/x/oauth2"
)

// Client is a thin wrapper around go-github scoped to a single repo.
type Client struct {
	gh    *github.Client
	owner string
	repo  string
}

// NewClient constructs a Client authenticated with a PAT.
func NewClient(pat, owner, repo string) *Client {
	ts := oauth2.StaticTokenSource(&oauth2.Token{AccessToken: pat})
	tc := oauth2.NewClient(context.Background(), ts)
	return &Client{
		gh:    github.NewClient(tc),
		owner: owner,
		repo:  repo,
	}
}

// GetRegistrationToken calls GitHub's API to issue a short-lived runner registration token.
// The token is valid for 1 hour and scoped only to registering one runner — it cannot be
// used to read code, secrets, or any other repo resource.
func (c *Client) GetRegistrationToken(ctx context.Context) (string, error) {
	token, _, err := c.gh.Actions.CreateRegistrationToken(ctx, c.owner, c.repo)
	if err != nil {
		return "", fmt.Errorf("github: create registration token: %w", err)
	}
	return token.GetToken(), nil
}

// RemoveRunner deregisters a self-hosted runner by its numeric GitHub runner ID.
// Called defensively on job completion in case the container exited without self-deregistering.
func (c *Client) RemoveRunner(ctx context.Context, runnerID int64) error {
	_, err := c.gh.Actions.DeleteRunner(ctx, c.owner, c.repo, runnerID)
	if err != nil {
		return fmt.Errorf("github: delete runner %d: %w", runnerID, err)
	}
	return nil
}
