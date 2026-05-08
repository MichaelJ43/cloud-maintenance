package run

import (
	"context"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"

	awsprovider "github.com/MichaelJ43/cloud-maintenance/internal/cloud/aws"
)

func githubToken(ctx context.Context, p *awsprovider.Provider, secretARN string) (string, error) {
	secretARN = strings.TrimSpace(secretARN)
	if secretARN == "" || p == nil || p.Secrets == nil {
		return "", nil
	}
	out, err := p.Secrets.GetSecretValue(ctx, &secretsmanager.GetSecretValueInput{
		SecretId: aws.String(secretARN),
	})
	if err != nil {
		return "", err
	}
	if out.SecretString != nil {
		return strings.TrimSpace(*out.SecretString), nil
	}
	return "", nil
}
