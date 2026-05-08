package awsprovider

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	awscfg "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/cloudtrail"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatchlogs"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/aws/aws-sdk-go-v2/service/guardduty"
	"github.com/aws/aws-sdk-go-v2/service/iam"
	"github.com/aws/aws-sdk-go-v2/service/resourcegroupstaggingapi"
	"github.com/aws/aws-sdk-go-v2/service/s3control"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	"github.com/aws/aws-sdk-go-v2/service/sts"

	"github.com/MichaelJ43/cloud-maintenance/internal/cloud"
)

// Provider implements cloud.Provider using AWS SDK v2 (read-only APIs).
type Provider struct {
	logs    *logsSvc
	tags    *tagsSvc
	sg      *sgSvc
	iam     *iamSvc
	account *accountSvc
	Secrets *secretsmanager.Client
	cfg     aws.Config
}

func New(ctx context.Context) (*Provider, error) {
	cfg, err := awscfg.LoadDefaultConfig(ctx)
	if err != nil {
		return nil, err
	}
	region := cfg.Region
	if region == "" {
		region = "us-east-1"
	}
	stsc := sts.NewFromConfig(cfg)
	s3ctl := s3control.NewFromConfig(cfg, func(o *s3control.Options) {
		o.Region = region
	})
	p := &Provider{
		cfg:  cfg,
		logs: &logsSvc{cwl: cloudwatchlogs.NewFromConfig(cfg)},
		tags: &tagsSvc{rgta: resourcegroupstaggingapi.NewFromConfig(cfg)},
		sg:   &sgSvc{ec2: ec2.NewFromConfig(cfg)},
		iam:  &iamSvc{iam: iam.NewFromConfig(cfg)},
		account: &accountSvc{
			iam:       iam.NewFromConfig(cfg),
			s3ctl:     s3ctl,
			sts:       stsc,
			trail:     cloudtrail.NewFromConfig(cfg),
			guardduty: guardduty.NewFromConfig(cfg),
		},
		Secrets: secretsmanager.NewFromConfig(cfg),
	}
	return p, nil
}

func (p *Provider) Logs() cloud.Logs { return p.logs }

func (p *Provider) Tags() cloud.Tags { return p.tags }

func (p *Provider) SecurityGroups() cloud.SecurityGroups { return p.sg }

func (p *Provider) IAM() cloud.IAM { return p.iam }

func (p *Provider) Account() cloud.Account { return p.account }
