package githubx

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type PullRequest struct {
	State    string     `json:"state"`
	MergedAt *time.Time `json:"merged_at"`
	ClosedAt *time.Time `json:"closed_at"`
}

func FetchPull(ctx context.Context, token, owner, repo string, number int) (*PullRequest, error) {
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/pulls/%d", owner, repo, number)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(token))
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("github: unexpected status %s", resp.Status)
	}
	var pr PullRequest
	if err := json.NewDecoder(resp.Body).Decode(&pr); err != nil {
		return nil, err
	}
	return &pr, nil
}

// ParsePullURL extracts owner, repo, number from https://github.com/org/repo/pull/123
func ParsePullURL(gitLink string) (owner, repo string, number int, ok bool) {
	gitLink = strings.TrimSpace(gitLink)
	const prefix = "https://github.com/"
	if !strings.HasPrefix(gitLink, prefix) {
		return "", "", 0, false
	}
	rest := strings.TrimPrefix(gitLink, prefix)
	parts := strings.Split(rest, "/")
	if len(parts) < 4 {
		return "", "", 0, false
	}
	owner = parts[0]
	repo = parts[1]
	if !strings.EqualFold(parts[2], "pull") {
		return "", "", 0, false
	}
	var n int
	_, err := fmt.Sscanf(parts[3], "%d", &n)
	if err != nil || n <= 0 {
		return "", "", 0, false
	}
	return owner, repo, n, true
}
