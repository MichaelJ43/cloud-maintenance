package config

import (
	"bytes"
	"context"
	_ "embed"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

//go:embed default.yaml
var embeddedDefault []byte

// Root is the full configuration document (notifications + profiles).
type Root struct {
	Notifications     NotificationsConfig `yaml:"notifications"`
	Enforcer          EnforcerProfile     `yaml:"enforcer"`
	AccountChecker    AccountProfile      `yaml:"account_checker"`
}

type NotificationsConfig struct {
	SNSTopicARN    string         `yaml:"sns_topic_arn"`
	OverrideEmail  string         `yaml:"override_email"`
	Backoff        BackoffConfig  `yaml:"backoff"`
	DigestMaxItems int            `yaml:"digest_max_items"`
}

type BackoffConfig struct {
	BaseDelay   Duration `yaml:"base_delay"`
	MaxDelay    Duration `yaml:"max_delay"`
	ExponentCap int      `yaml:"exponent_cap"`
}

// Duration wraps time.Duration for YAML like "1h".
type Duration struct {
	time.Duration
}

func (d *Duration) UnmarshalYAML(n *yaml.Node) error {
	var s string
	if err := n.Decode(&s); err != nil {
		return err
	}
	parsed, err := time.ParseDuration(strings.TrimSpace(s))
	if err != nil {
		return fmt.Errorf("parse duration %q: %w", s, err)
	}
	d.Duration = parsed
	return nil
}

type EnforcerProfile struct {
	RulesEnabled        []string              `yaml:"rules_enabled"`
	RequiredTags        RequiredTagsConfig    `yaml:"required_tags"`
	LogRetentionBuckets []LogRetentionBucket  `yaml:"log_retention_buckets"`
	SGDenyIngress       []SGDenyRule          `yaml:"sg_deny_ingress"`
	IAMDeny             IAMDenyConfig         `yaml:"iam_deny"`
	Preview             PreviewConfig         `yaml:"preview"`
}

type RequiredTagsConfig struct {
	Always []string           `yaml:"always"`
	When   []ConditionalReq `yaml:"when"`
}

type ConditionalReq struct {
	If      map[string]string `yaml:"if"`
	Require []string          `yaml:"require"`
}

type LogRetentionBucket struct {
	MaxBytes int64 `yaml:"max_bytes"`
	Days     int32 `yaml:"days"`
}

type SGDenyRule struct {
	CIDR     string   `yaml:"cidr"`
	Ports    []int32  `yaml:"ports"`
	Protocol string   `yaml:"protocol"`
}

type IAMDenyConfig struct {
	InlinePolicies   bool     `yaml:"inline_policies"`
	WildcardActions  bool     `yaml:"wildcard_actions"`
	AllowlistRoles   []string `yaml:"allowlist_roles"`
}

type PreviewConfig struct {
	GitHubSecretARN   string `yaml:"github_secret_arn"`
	ClosedGraceHours  int    `yaml:"closed_grace_hours"`
}

type AccountProfile struct {
	RulesEnabled    []string           `yaml:"rules_enabled"`
	PasswordPolicy  PasswordPolicyExpect `yaml:"password_policy"`
}

type PasswordPolicyExpect struct {
	MinimumPasswordLength int  `yaml:"minimum_password_length"`
	RequireSymbols        bool `yaml:"require_symbols"`
	RequireNumbers        bool `yaml:"require_numbers"`
	RequireUppercase      bool `yaml:"require_uppercase"`
	RequireLowercase      bool `yaml:"require_lowercase"`
}

// LoadRoot reads embedded defaults, optional merge file from CLOUD_MAINTENANCE_CONFIG_PATH,
// and applies environment overrides.
func LoadRoot(ctx context.Context) (*Root, error) {
	_ = ctx
	base := embeddedDefault
	r := &Root{}
	if err := yaml.Unmarshal(base, r); err != nil {
		return nil, fmt.Errorf("embedded default: %w", err)
	}
	if path := strings.TrimSpace(os.Getenv("CLOUD_MAINTENANCE_CONFIG_PATH")); path != "" {
		b, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("read config %s: %w", path, err)
		}
		overlay := &Root{}
		if err := yaml.Unmarshal(b, overlay); err != nil {
			return nil, fmt.Errorf("parse overlay: %w", err)
		}
		mergeRoot(r, overlay)
	}
	if v := strings.TrimSpace(os.Getenv("CLOUD_MAINTENANCE_SNS_TOPIC_ARN")); v != "" {
		r.Notifications.SNSTopicARN = v
	}
	if v := strings.TrimSpace(os.Getenv("CLOUD_MAINTENANCE_GITHUB_SECRET_ARN")); v != "" {
		r.Enforcer.Preview.GitHubSecretARN = v
	}
	if v := strings.TrimSpace(os.Getenv("CLOUD_MAINTENANCE_STATE_TABLE")); v != "" {
		_ = v // consumed by notifier caller via env
	}
	return r, nil
}

func mergeRoot(dst, src *Root) {
	if src == nil {
		return
	}
	if src.Notifications.SNSTopicARN != "" {
		dst.Notifications.SNSTopicARN = src.Notifications.SNSTopicARN
	}
	if src.Notifications.OverrideEmail != "" {
		dst.Notifications.OverrideEmail = src.Notifications.OverrideEmail
	}
	if src.Notifications.Backoff.BaseDelay.Duration != 0 {
		dst.Notifications.Backoff.BaseDelay = src.Notifications.Backoff.BaseDelay
	}
	if src.Notifications.Backoff.MaxDelay.Duration != 0 {
		dst.Notifications.Backoff.MaxDelay = src.Notifications.Backoff.MaxDelay
	}
	if src.Notifications.Backoff.ExponentCap != 0 {
		dst.Notifications.Backoff.ExponentCap = src.Notifications.Backoff.ExponentCap
	}
	if src.Notifications.DigestMaxItems != 0 {
		dst.Notifications.DigestMaxItems = src.Notifications.DigestMaxItems
	}
	if len(src.Enforcer.RulesEnabled) > 0 {
		dst.Enforcer.RulesEnabled = append([]string(nil), src.Enforcer.RulesEnabled...)
	}
	if len(src.Enforcer.RequiredTags.Always) > 0 {
		dst.Enforcer.RequiredTags.Always = append([]string(nil), src.Enforcer.RequiredTags.Always...)
	}
	if len(src.Enforcer.RequiredTags.When) > 0 {
		dst.Enforcer.RequiredTags.When = append([]ConditionalReq(nil), src.Enforcer.RequiredTags.When...)
	}
	if len(src.Enforcer.LogRetentionBuckets) > 0 {
		dst.Enforcer.LogRetentionBuckets = append([]LogRetentionBucket(nil), src.Enforcer.LogRetentionBuckets...)
	}
	if len(src.Enforcer.SGDenyIngress) > 0 {
		dst.Enforcer.SGDenyIngress = append([]SGDenyRule(nil), src.Enforcer.SGDenyIngress...)
	}
	dst.Enforcer.IAMDeny.InlinePolicies = src.Enforcer.IAMDeny.InlinePolicies || dst.Enforcer.IAMDeny.InlinePolicies
	dst.Enforcer.IAMDeny.WildcardActions = src.Enforcer.IAMDeny.WildcardActions || dst.Enforcer.IAMDeny.WildcardActions
	if len(src.Enforcer.IAMDeny.AllowlistRoles) > 0 {
		dst.Enforcer.IAMDeny.AllowlistRoles = append([]string(nil), src.Enforcer.IAMDeny.AllowlistRoles...)
	}
	if src.Enforcer.Preview.GitHubSecretARN != "" {
		dst.Enforcer.Preview.GitHubSecretARN = src.Enforcer.Preview.GitHubSecretARN
	}
	if src.Enforcer.Preview.ClosedGraceHours != 0 {
		dst.Enforcer.Preview.ClosedGraceHours = src.Enforcer.Preview.ClosedGraceHours
	}
	if len(src.AccountChecker.RulesEnabled) > 0 {
		dst.AccountChecker.RulesEnabled = append([]string(nil), src.AccountChecker.RulesEnabled...)
	}
	if src.AccountChecker.PasswordPolicy.MinimumPasswordLength != 0 {
		dst.AccountChecker.PasswordPolicy = src.AccountChecker.PasswordPolicy
	}
}

// ParseRootFromReader is used in tests.
func ParseRootFromReader(r io.Reader) (*Root, error) {
	var buf bytes.Buffer
	if _, err := io.Copy(&buf, r); err != nil {
		return nil, err
	}
	out := &Root{}
	if err := yaml.Unmarshal(buf.Bytes(), out); err != nil {
		return nil, err
	}
	return out, nil
}
