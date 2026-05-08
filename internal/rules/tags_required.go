package rules

import (
	"context"
	"fmt"
	"strings"

	"github.com/MichaelJ43/cloud-maintenance/internal/cloud"
	"github.com/MichaelJ43/cloud-maintenance/internal/config"
)

func EvalTagsRequired(ctx context.Context, p cloud.Provider, root *config.Root) ([]Violation, error) {
	var violations []Violation
	var token *string
	cfg := root.Enforcer.RequiredTags
	for {
		res, nt, err := p.Tags().GetResources(ctx, token)
		if err != nil {
			return violations, err
		}
		for _, r := range res {
			req := requiredKeysForResource(cfg, r.Tags)
			var missing []string
			for _, k := range req {
				if _, ok := r.Tags[k]; !ok || strings.TrimSpace(r.Tags[k]) == "" {
					missing = append(missing, k)
				}
			}
			if len(missing) > 0 {
				violations = append(violations, Violation{
					Rule:     "tags.required",
					Resource: r.ARN,
					Summary:  fmt.Sprintf("missing required tag keys: %s", strings.Join(missing, ", ")),
					Detail:   "Apply required tags at creation time (Terraform default_tags / CI generated tags).",
				})
			}
		}
		token = nt
		if token == nil {
			break
		}
	}
	return violations, nil
}

func requiredKeysForResource(cfg config.RequiredTagsConfig, tags map[string]string) []string {
	out := append([]string(nil), cfg.Always...)
	for _, cond := range cfg.When {
		if matchTags(cond.If, tags) {
			out = append(out, cond.Require...)
		}
	}
	return dedupeStrings(out)
}

func matchTags(ifTags map[string]string, tags map[string]string) bool {
	for k, want := range ifTags {
		got, ok := tags[k]
		if !ok || got != want {
			return false
		}
	}
	return true
}

func dedupeStrings(in []string) []string {
	seen := map[string]struct{}{}
	var out []string
	for _, s := range in {
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	return out
}
