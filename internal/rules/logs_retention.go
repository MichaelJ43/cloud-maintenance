package rules

import (
	"context"
	"fmt"

	"github.com/MichaelJ43/cloud-maintenance/internal/cloud"
	"github.com/MichaelJ43/cloud-maintenance/internal/config"
)

func EvalLogsRetention(ctx context.Context, p cloud.Provider, root *config.Root) ([]Violation, error) {
	var violations []Violation
	var token *string
	buckets := root.Enforcer.LogRetentionBuckets
	for {
		groups, nt, err := p.Logs().ListLogGroups(ctx, token)
		if err != nil {
			return violations, err
		}
		for _, lg := range groups {
			want := desiredRetention(lg.StoredBytes, buckets)
			got := lg.RetentionDays
			if got != want {
				violations = append(violations, Violation{
					Rule:     "logs.retention",
					Resource: lg.Name,
					Summary:  fmt.Sprintf("retention mismatch (have %d days, want %d based on ~%d stored bytes)", got, want, lg.StoredBytes),
					Detail:   "Adjust CloudWatch Logs retention for this group to match org policy (see central config buckets).",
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

func desiredRetention(stored int64, buckets []config.LogRetentionBucket) int32 {
	for _, b := range buckets {
		if b.MaxBytes < 0 || stored <= b.MaxBytes {
			return b.Days
		}
	}
	if len(buckets) == 0 {
		return 14
	}
	return buckets[len(buckets)-1].Days
}
