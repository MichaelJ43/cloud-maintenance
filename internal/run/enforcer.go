package run

import (
	"context"
	"fmt"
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

var enforcerEvaluators = map[string]rules.Evaluator{
	"logs.retention": rules.EvalLogsRetention,
	"tags.required":  rules.EvalTagsRequired,
	"sg.ingress":     rules.EvalSGIngress,
	"iam.policies":   rules.EvalIAMPolicies,
}

// Enforcer executes configured detect-only rules and sends digest notifications.
func Enforcer(ctx context.Context) error {
	root, err := config.LoadRoot(ctx)
	if err != nil {
		return err
	}
	awsp, err := awsprovider.New(ctx)
	if err != nil {
		return err
	}
	awscfg, err := awscfg.LoadDefaultConfig(ctx)
	if err != nil {
		return err
	}

	notifier, err := notify.NewFromEnv(ctx, sns.NewFromConfig(awscfg), dynamodb.NewFromConfig(awscfg), root)
	if err != nil {
		slog.Error("notifier disabled", "err", err)
		if os.Getenv("CLOUD_MAINTENANCE_REQUIRE_NOTIFIER") == "true" {
			return err
		}
	}

	var all []rules.Violation
	for _, name := range root.Enforcer.RulesEnabled {
		switch name {
		case "preview.stale":
			tok, terr := githubToken(ctx, awsp, root.Enforcer.Preview.GitHubSecretARN)
			if terr != nil {
				return fmt.Errorf("github token: %w", terr)
			}
			v, err := rules.EvalPreviewStale(ctx, awsp, root, tok)
			if err != nil {
				return fmt.Errorf("rule %s: %w", name, err)
			}
			all = append(all, v...)
		default:
			fn := enforcerEvaluators[name]
			if fn == nil {
				slog.Warn("unknown rule", "rule", name)
				continue
			}
			v, err := fn(ctx, awsp, root)
			if err != nil {
				return fmt.Errorf("rule %s: %w", name, err)
			}
			all = append(all, v...)
		}
	}

	if notifier == nil {
		slog.Info("violations found (no notifier)", "count", len(all))
		return nil
	}
	return notifier.SendViolations(ctx, all)
}
