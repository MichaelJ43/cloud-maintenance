package rules

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/aws/smithy-go"
	"github.com/MichaelJ43/cloud-maintenance/internal/cloud"
	"github.com/MichaelJ43/cloud-maintenance/internal/config"
)

func EvalAccountPasswordPolicy(ctx context.Context, p cloud.Provider, root *config.Root) ([]Violation, error) {
	var violations []Violation
	exp := root.AccountChecker.PasswordPolicy
	pol, err := p.Account().GetPasswordPolicy(ctx)
	if err != nil {
		return nil, err
	}
	if pol == nil {
		violations = append(violations, Violation{
			Rule:     "account.password_policy",
			Resource: "aws_account",
			Summary:  "account password policy is not configured",
			Detail:   "Enable an IAM account password policy matching organizational minimums.",
		})
		return violations, nil
	}
	if exp.MinimumPasswordLength > 0 && pol.MinimumPasswordLength < int32(exp.MinimumPasswordLength) {
		violations = append(violations, Violation{
			Rule:     "account.password_policy",
			Resource: "aws_account",
			Summary:  fmt.Sprintf("MinimumPasswordLength=%d below required %d", pol.MinimumPasswordLength, exp.MinimumPasswordLength),
			Detail:   "Raise IAM password policy minimum length.",
		})
	}
	if exp.RequireSymbols && !pol.RequireSymbols {
		violations = append(violations, Violation{Rule: "account.password_policy", Resource: "aws_account", Summary: "RequireSymbols=false", Detail: "Enable symbol requirement."})
	}
	if exp.RequireNumbers && !pol.RequireNumbers {
		violations = append(violations, Violation{Rule: "account.password_policy", Resource: "aws_account", Summary: "RequireNumbers=false", Detail: "Enable number requirement."})
	}
	if exp.RequireUppercase && !pol.RequireUppercaseCharacters {
		violations = append(violations, Violation{Rule: "account.password_policy", Resource: "aws_account", Summary: "RequireUppercaseCharacters=false", Detail: "Enable uppercase requirement."})
	}
	if exp.RequireLowercase && !pol.RequireLowercaseCharacters {
		violations = append(violations, Violation{Rule: "account.password_policy", Resource: "aws_account", Summary: "RequireLowercaseCharacters=false", Detail: "Enable lowercase requirement."})
	}
	return violations, nil
}

func EvalAccountS3PublicAccessBlock(ctx context.Context, p cloud.Provider, _ *config.Root) ([]Violation, error) {
	cfg, err := p.Account().GetS3PublicAccessBlock(ctx)
	if err != nil {
		var ae smithy.APIError
		if errors.As(err, &ae) && strings.Contains(strings.ToLower(ae.ErrorCode()), "nosuchpublicaccessblockconfiguration") {
			return []Violation{{
				Rule:     "account.s3_public_access_block",
				Resource: "aws_account",
				Summary:  "account-level S3 Block Public Access is not configured",
				Detail:   "Enable all four Block Public Access settings at the account level.",
			}}, nil
		}
		return nil, err
	}
	if cfg == nil {
		return []Violation{{
			Rule:     "account.s3_public_access_block",
			Resource: "aws_account",
			Summary:  "could not read account-level S3 public access block configuration",
			Detail:   "Investigate IAM permissions for s3:GetAccountPublicAccessBlock / account public access APIs.",
		}}, nil
	}
	ok := cfg.BlockPublicAcls && cfg.IgnorePublicAcls && cfg.BlockPublicPolicy && cfg.RestrictPublicBuckets
	if !ok {
		return []Violation{{
			Rule:     "account.s3_public_access_block",
			Resource: "aws_account",
			Summary:  fmt.Sprintf("S3 account public access block not fully enabled: BlockPublicAcls=%v IgnorePublicAcls=%v BlockPublicPolicy=%v RestrictPublicBuckets=%v",
				cfg.BlockPublicAcls, cfg.IgnorePublicAcls, cfg.BlockPublicPolicy, cfg.RestrictPublicBuckets),
			Detail: "Enable all four settings.",
		}}, nil
	}
	return nil, nil
}

func EvalAccountCloudTrailEnabled(ctx context.Context, p cloud.Provider, _ *config.Root) ([]Violation, error) {
	trails, err := p.Account().ListCloudTrails(ctx)
	if err != nil {
		return nil, err
	}
	if len(trails) == 0 {
		return []Violation{{
			Rule:     "account.cloudtrail_enabled",
			Resource: "aws_account",
			Summary:  "no CloudTrail trails found in this account/region query",
			Detail:   "Create at least one multi-region trail with logging enabled.",
		}}, nil
	}
	for _, t := range trails {
		name := strings.TrimSpace(t.Name)
		if name == "" {
			continue
		}
		on, err := p.Account().GetTrailLogging(ctx, name)
		if err != nil {
			continue
		}
		if on {
			return nil, nil
		}
	}
	return []Violation{{
		Rule:     "account.cloudtrail_enabled",
		Resource: "aws_account",
		Summary:  "no CloudTrail trails appear to have logging enabled (DescribeTrails/GetTrailStatus)",
		Detail:   "Enable logging on at least one trail.",
	}}, nil
}

func EvalAccountGuardDutyEnabled(ctx context.Context, p cloud.Provider, _ *config.Root) ([]Violation, error) {
	ids, err := p.Account().ListGuardDutyDetectors(ctx)
	if err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return []Violation{{
			Rule:     "account.guardduty_enabled",
			Resource: "aws_account",
			Summary:  "no GuardDuty detectors found",
			Detail:   "Enable GuardDuty in this region/account.",
		}}, nil
	}
	for _, id := range ids {
		ok, err := p.Account().GuardDutyEnabled(ctx, id)
		if err != nil {
			continue
		}
		if ok {
			return nil, nil
		}
	}
	return []Violation{{
		Rule:     "account.guardduty_enabled",
		Resource: "aws_account",
		Summary:  "GuardDuty detectors exist but none appear ENABLED",
		Detail:   "Enable GuardDuty detector status.",
	}}, nil
}
