package rules

import (
	"context"

	"github.com/MichaelJ43/cloud-maintenance/internal/cloud"
	"github.com/MichaelJ43/cloud-maintenance/internal/config"
)

// Violation describes a detect-only finding (no remediation from Lambda).
type Violation struct {
	Rule     string
	Resource string
	Summary  string
	Detail   string
}

// Evaluator evaluates a single named rule using shared config.
type Evaluator func(ctx context.Context, p cloud.Provider, root *config.Root) ([]Violation, error)
