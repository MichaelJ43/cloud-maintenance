package awsprovider

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/MichaelJ43/cloud-maintenance/internal/cloud"
)

type sgSvc struct {
	ec2 *ec2.Client
}

func (s *sgSvc) DescribeSecurityGroups(ctx context.Context, nextToken *string) ([]cloud.SecurityGroup, *string, error) {
	out, err := s.ec2.DescribeSecurityGroups(ctx, &ec2.DescribeSecurityGroupsInput{
		NextToken: nextToken,
		MaxResults: aws.Int32(100),
	})
	if err != nil {
		return nil, nil, err
	}
	var res []cloud.SecurityGroup
	for _, sg := range out.SecurityGroups {
		id := aws.ToString(sg.GroupId)
		vpc := aws.ToString(sg.VpcId)
		name := aws.ToString(sg.GroupName)
		var ingress []cloud.IPPermission
		for _, p := range sg.IpPermissions {
			ingress = append(ingress, ipPermFromSDK(p))
		}
		res = append(res, cloud.SecurityGroup{
			ID: id, VPCID: vpc, Name: name, Ingress: ingress,
		})
	}
	return res, out.NextToken, nil
}

func ipPermFromSDK(p types.IpPermission) cloud.IPPermission {
	proto := aws.ToString(p.IpProtocol)
	fp := int32(-1)
	tp := int32(-1)
	if p.FromPort != nil {
		fp = *p.FromPort
	}
	if p.ToPort != nil {
		tp = *p.ToPort
	}
	var cidrs []string
	for _, r := range p.IpRanges {
		cidrs = append(cidrs, aws.ToString(r.CidrIp))
	}
	var pl []string
	for _, pr := range p.PrefixListIds {
		pl = append(pl, aws.ToString(pr.PrefixListId))
	}
	desc := ""
	if len(p.IpRanges) > 0 && p.IpRanges[0].Description != nil {
		desc = aws.ToString(p.IpRanges[0].Description)
	}
	return cloud.IPPermission{
		Protocol:      proto,
		FromPort:      fp,
		ToPort:        tp,
		CIDRs:         cidrs,
		Description:   desc,
		PrefixListIDs: pl,
	}
}
