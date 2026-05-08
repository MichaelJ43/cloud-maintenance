package awsprovider

import (
	"context"
	"errors"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudtrail"
	"github.com/aws/aws-sdk-go-v2/service/guardduty"
	gdtypes "github.com/aws/aws-sdk-go-v2/service/guardduty/types"
	"github.com/aws/aws-sdk-go-v2/service/iam"
	iamtypes "github.com/aws/aws-sdk-go-v2/service/iam/types"
	"github.com/aws/aws-sdk-go-v2/service/s3control"
	"github.com/aws/aws-sdk-go-v2/service/sts"
	"github.com/MichaelJ43/cloud-maintenance/internal/cloud"
)

type accountSvc struct {
	iam       *iam.Client
	s3ctl     *s3control.Client
	sts       *sts.Client
	trail     *cloudtrail.Client
	guardduty *guardduty.Client
}

func (a *accountSvc) GetPasswordPolicy(ctx context.Context) (*cloud.PasswordPolicy, error) {
	out, err := a.iam.GetAccountPasswordPolicy(ctx, &iam.GetAccountPasswordPolicyInput{})
	if err != nil {
		var nfe *iamtypes.NoSuchEntityException
		if errors.As(err, &nfe) {
			return nil, nil
		}
		return nil, err
	}
	p := out.PasswordPolicy
	if p == nil {
		return nil, nil
	}
	return &cloud.PasswordPolicy{
		MinimumPasswordLength:      aws.ToInt32(p.MinimumPasswordLength),
		RequireSymbols:             p.RequireSymbols,
		RequireNumbers:             p.RequireNumbers,
		RequireUppercaseCharacters: p.RequireUppercaseCharacters,
		RequireLowercaseCharacters: p.RequireLowercaseCharacters,
	}, nil
}

func (a *accountSvc) GetS3PublicAccessBlock(ctx context.Context) (*cloud.S3PublicAccessBlock, error) {
	id, err := a.sts.GetCallerIdentity(ctx, &sts.GetCallerIdentityInput{})
	if err != nil {
		return nil, err
	}
	if id.Account == nil {
		return nil, errors.New("sts: missing account id")
	}
	out, err := a.s3ctl.GetPublicAccessBlock(ctx, &s3control.GetPublicAccessBlockInput{
		AccountId: id.Account,
	})
	if err != nil {
		return nil, err
	}
	cfg := out.PublicAccessBlockConfiguration
	if cfg == nil {
		return nil, nil
	}
	return &cloud.S3PublicAccessBlock{
		BlockPublicAcls:       aws.ToBool(cfg.BlockPublicAcls),
		IgnorePublicAcls:      aws.ToBool(cfg.IgnorePublicAcls),
		BlockPublicPolicy:     aws.ToBool(cfg.BlockPublicPolicy),
		RestrictPublicBuckets: aws.ToBool(cfg.RestrictPublicBuckets),
	}, nil
}

func (a *accountSvc) GetTrailLogging(ctx context.Context, trailName string) (bool, error) {
	in := &cloudtrail.GetTrailStatusInput{}
	if trailName != "" {
		in.Name = aws.String(trailName)
	}
	out, err := a.trail.GetTrailStatus(ctx, in)
	if err != nil {
		return false, err
	}
	return aws.ToBool(out.IsLogging), nil
}

func (a *accountSvc) ListCloudTrails(ctx context.Context) ([]cloud.TrailSummary, error) {
	out, err := a.trail.DescribeTrails(ctx, &cloudtrail.DescribeTrailsInput{})
	if err != nil {
		return nil, err
	}
	var res []cloud.TrailSummary
	for _, t := range out.TrailList {
		res = append(res, cloud.TrailSummary{
			Name:       aws.ToString(t.Name),
			ARN:        aws.ToString(t.TrailARN),
			IsOrgTrail: aws.ToBool(t.IsOrganizationTrail),
			HomeRegion: aws.ToString(t.HomeRegion),
		})
	}
	return res, nil
}

func (a *accountSvc) ListGuardDutyDetectors(ctx context.Context) ([]string, error) {
	out, err := a.guardduty.ListDetectors(ctx, &guardduty.ListDetectorsInput{})
	if err != nil {
		return nil, err
	}
	return out.DetectorIds, nil
}

func (a *accountSvc) GuardDutyEnabled(ctx context.Context, detectorID string) (bool, error) {
	out, err := a.guardduty.GetDetector(ctx, &guardduty.GetDetectorInput{DetectorId: aws.String(detectorID)})
	if err != nil {
		return false, err
	}
	return out.Status == gdtypes.DetectorStatusEnabled, nil
}
