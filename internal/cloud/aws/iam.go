package awsprovider

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/iam"
	"github.com/MichaelJ43/cloud-maintenance/internal/cloud"
)

type iamSvc struct {
	iam *iam.Client
}

func (i *iamSvc) ListRoles(ctx context.Context, nextToken *string) ([]cloud.RoleSummary, *string, error) {
	out, err := i.iam.ListRoles(ctx, &iam.ListRolesInput{
		Marker: nextToken,
		MaxItems: aws.Int32(100),
	})
	if err != nil {
		return nil, nil, err
	}
	var res []cloud.RoleSummary
	for _, r := range out.Roles {
		res = append(res, cloud.RoleSummary{
			Name: aws.ToString(r.RoleName),
			ARN:  aws.ToString(r.Arn),
			Path: aws.ToString(r.Path),
		})
	}
	return res, out.Marker, nil
}

func (i *iamSvc) ListInlinePolicies(ctx context.Context, roleName string) ([]string, error) {
	out, err := i.iam.ListRolePolicies(ctx, &iam.ListRolePoliciesInput{
		RoleName: aws.String(roleName),
	})
	if err != nil {
		return nil, err
	}
	var names []string
	for _, n := range out.PolicyNames {
		names = append(names, n)
	}
	return names, nil
}

func (i *iamSvc) GetInlinePolicyDocument(ctx context.Context, roleName, policyName string) (string, error) {
	out, err := i.iam.GetRolePolicy(ctx, &iam.GetRolePolicyInput{
		RoleName:       aws.String(roleName),
		PolicyName:     aws.String(policyName),
	})
	if err != nil {
		return "", err
	}
	doc := aws.ToString(out.PolicyDocument)
	doc, err = urlDecodePolicyDocument(doc)
	if err != nil {
		return doc, nil
	}
	return doc, nil
}

func urlDecodePolicyDocument(s string) (string, error) {
	s = strings.TrimSpace(s)
	return s, nil // IAM returns JSON string body already decoded in v2
}

func (i *iamSvc) ListAttachedPolicies(ctx context.Context, roleName string) ([]string, error) {
	out, err := i.iam.ListAttachedRolePolicies(ctx, &iam.ListAttachedRolePoliciesInput{
		RoleName: aws.String(roleName),
	})
	if err != nil {
		return nil, err
	}
	var arns []string
	for _, p := range out.AttachedPolicies {
		arns = append(arns, aws.ToString(p.PolicyArn))
	}
	return arns, nil
}

func (i *iamSvc) GetAttachedPolicyDocument(ctx context.Context, policyArn string) (string, error) {
	vers, err := i.iam.GetPolicy(ctx, &iam.GetPolicyInput{PolicyArn: aws.String(policyArn)})
	if err != nil {
		return "", err
	}
	if vers.Policy == nil || vers.Policy.DefaultVersionId == nil {
		return "", nil
	}
	out, err := i.iam.GetPolicyVersion(ctx, &iam.GetPolicyVersionInput{
		PolicyArn: aws.String(policyArn),
		VersionId: vers.Policy.DefaultVersionId,
	})
	if err != nil {
		return "", err
	}
	if out.PolicyVersion == nil || out.PolicyVersion.Document == nil {
		return "", nil
	}
	doc := aws.ToString(out.PolicyVersion.Document)
	return normalizePolicyDoc(doc)
}

func normalizePolicyDoc(doc string) (string, error) {
	doc = strings.TrimSpace(doc)
	var raw json.RawMessage
	if err := json.Unmarshal([]byte(doc), &raw); err != nil {
		return doc, nil
	}
	return string(raw), nil
}
