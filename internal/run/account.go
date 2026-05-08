package run

import (
	"context"
	"log/slog"
	"os"

	awscfg "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/sns"

	"github.com/MichaelJ43/cloud-maintenance/internal/config"
	awsprovider "github.com/MichaelJ43/cloud-maintenance/internal/cloud/aws"
	"github.com/MichaelJ43/cloud-maintenance/internal/notify"
	"github.com/MichaelJ43/cloud-maintenance/internal/rules"
)

var accountEvaluators = map[string]rules.Evaluator{
	"account.password_policy":        rules.EvalAccountPasswordPolicy,
	"account.s3_public_access_block": rules.EvalAccountS3PublicAccessBlock,
	"account.cloudtrail_enabled":     rules.EvalAccountCloudTrailEnabled,
	"account.guardduty_enabled":      rules.EvalAccountGuardDutyEnabled,
}

// AccountChecker evaluates account-level posture checks (read-only).
func AccountChecker(ctx context.Context) error {
	root, err := config.LoadRoot(ctx)
	if err != nil {
		return err
	}
	awsp, err := awsprovider.New(ctx)
	if err != nil {
		return err
	}
	cfg, err := awscfg.LoadDefaultConfig(ctx)
	if err != nil {
		return err
	}

	notifier, err := notify.NewFromEnv(ctx, sns.NewFromConfig(cfg), dynamodb.NewFromConfig(cfg), root)
	if err != nil {
		slog.Error("notifier disabled", "err", err)
		if os.Getenv("CLOUD_MAINTENANCE_REQUIRE_NOTIFIER") == "true" {
			return err
		}
	}

	var all []rules.Violation
	for _, name := range root.AccountChecker.RulesEnabled {
		fn := accountEvaluators[name]
		if fn == nil {
			slog.Warn("unknown account rule", "rule", name)
			continue
		}
		v, err := fn(ctx, awsp, root)
		if err != nil {
			return err
		}
		all = append(all, v...)
	}

	if notifier == nil {
		slog.Info("account violations found (no notifier)", "count", len(all))
		return nil
	}
	return notifier.SendViolations(ctx, all)
}
