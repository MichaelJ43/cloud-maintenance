package awsprovider

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/resourcegroupstaggingapi"
	"github.com/MichaelJ43/cloud-maintenance/internal/cloud"
)

type tagsSvc struct {
	rgta *resourcegroupstaggingapi.Client
}

func (t *tagsSvc) GetResources(ctx context.Context, nextToken *string) ([]cloud.TaggedResource, *string, error) {
	out, err := t.rgta.GetResources(ctx, &resourcegroupstaggingapi.GetResourcesInput{
		PaginationToken: nextToken,
		ResourcesPerPage: aws.Int32(50),
	})
	if err != nil {
		return nil, nil, err
	}
	var res []cloud.TaggedResource
	for _, rt := range out.ResourceTagMappingList {
		tags := map[string]string{}
		for _, tv := range rt.Tags {
			if tv.Key != nil && tv.Value != nil {
				tags[*tv.Key] = *tv.Value
			}
		}
		arn := ""
		if rt.ResourceARN != nil {
			arn = *rt.ResourceARN
		}
		res = append(res, cloud.TaggedResource{ARN: arn, Tags: tags})
	}
	return res, out.PaginationToken, nil
}
