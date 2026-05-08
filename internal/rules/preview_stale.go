package rules

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/MichaelJ43/cloud-maintenance/internal/cloud"
	"github.com/MichaelJ43/cloud-maintenance/internal/config"
	"github.com/MichaelJ43/cloud-maintenance/internal/githubx"
)

// EvalPreviewStale flags preview resources whose linked GitHub PR is closed/merged beyond grace.
func EvalPreviewStale(ctx context.Context, p cloud.Provider, root *config.Root, githubToken string) ([]Violation, error) {
	var violations []Violation
	if strings.TrimSpace(githubToken) == "" {
		return nil, nil
	}
	grace := root.Enforcer.Preview.ClosedGraceHours
	if grace <= 0 {
		grace = 24
	}
	graceDur := time.Duration(grace) * time.Hour

	var token *string
	for {
		res, nt, err := p.Tags().GetResources(ctx, token)
		if err != nil {
			return violations, err
		}
		for _, r := range res {
			if strings.TrimSpace(r.Tags["Preview"]) != "true" {
				continue
			}
			link := strings.TrimSpace(r.Tags["GitLink"])
			owner, repo, num, ok := githubx.ParsePullURL(link)
			if !ok {
				continue
			}
			pr, err := githubx.FetchPull(ctx, githubToken, owner, repo, num)
			if err != nil {
				violations = append(violations, Violation{
					Rule:     "preview.stale",
					Resource: r.ARN,
					Summary:  fmt.Sprintf("could not query GitHub PR %s/%s#%d: %v", owner, repo, num, err),
					Detail:   "Verify GitHub token scopes (repo read) and GitLink format.",
				})
				continue
			}
			state := strings.ToLower(strings.TrimSpace(pr.State))
			if state != "closed" {
				continue
			}
			end := time.Now().UTC()
			if pr.MergedAt != nil {
				end = pr.MergedAt.UTC()
			} else if pr.ClosedAt != nil {
				end = pr.ClosedAt.UTC()
			}
			if time.Since(end) < graceDur {
				continue
			}
			violations = append(violations, Violation{
				Rule:     "preview.stale",
				Resource: r.ARN,
				Summary:  fmt.Sprintf("preview resource linked to closed PR %s/%s#%d (ended %s)", owner, repo, num, end.Format(time.RFC3339)),
				Detail:   "Tear down preview infrastructure for merged/closed PRs after grace period.",
			})
		}
		token = nt
		if token == nil {
			break
		}
	}
	return violations, nil
}
