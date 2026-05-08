package cloud

import "context"

// Provider groups read-only inspectors used by rules.
type Provider interface {
	Logs() Logs
	Tags() Tags
	SecurityGroups() SecurityGroups
	IAM() IAM
	Account() Account
}

// Logs inspects CloudWatch log groups.
type Logs interface {
	ListLogGroups(ctx context.Context, nextToken *string) ([]LogGroup, *string, error)
}

// LogGroup is a subset of DescribeLogGroups fields needed by rules.
type LogGroup struct {
	Name          string
	StoredBytes   int64
	RetentionDays int32 // 0 means never expire / unset by rule semantics
}

// Tags wraps Resource Groups Tagging API.
type Tags interface {
	GetResources(ctx context.Context, nextToken *string) ([]TaggedResource, *string, error)
}

type TaggedResource struct {
	ARN  string
	Tags map[string]string
}

// SecurityGroups lists EC2 security groups.
type SecurityGroups interface {
	DescribeSecurityGroups(ctx context.Context, nextToken *string) ([]SecurityGroup, *string, error)
}

type SecurityGroup struct {
	ID       string
	VPCID    string
	Name     string
	Ingress  []IPPermission
}

type IPPermission struct {
	Protocol     string
	FromPort     int32
	ToPort       int32
	CIDRs        []string
	Description  string
	PrefixListIDs []string
}

// IAM lists roles and inline policies (read-only).
type IAM interface {
	ListRoles(ctx context.Context, nextToken *string) ([]RoleSummary, *string, error)
	ListInlinePolicies(ctx context.Context, roleName string) ([]string, error)
	GetInlinePolicyDocument(ctx context.Context, roleName, policyName string) (string, error)
	ListAttachedPolicies(ctx context.Context, roleName string) ([]string, error)
	GetAttachedPolicyDocument(ctx context.Context, policyArn string) (string, error)
}

type RoleSummary struct {
	Name string
	ARN  string
	Path string
}

// Account reads account-level settings for the config Lambda.
type Account interface {
	GetPasswordPolicy(ctx context.Context) (*PasswordPolicy, error)
	GetS3PublicAccessBlock(ctx context.Context) (*S3PublicAccessBlock, error)
	ListCloudTrails(ctx context.Context) ([]TrailSummary, error)
	GetTrailLogging(ctx context.Context, trailName string) (logging bool, err error)
	ListGuardDutyDetectors(ctx context.Context) ([]string, error)
	GuardDutyEnabled(ctx context.Context, detectorID string) (bool, error)
}

type PasswordPolicy struct {
	MinimumPasswordLength       int32
	RequireSymbols              bool
	RequireNumbers              bool
	RequireUppercaseCharacters   bool
	RequireLowercaseCharacters   bool
}

type S3PublicAccessBlock struct {
	BlockPublicAcls       bool
	IgnorePublicAcls      bool
	BlockPublicPolicy     bool
	RestrictPublicBuckets bool
}

type TrailSummary struct {
	Name   string
	ARN    string
	IsOrgTrail bool
	HomeRegion string
}
