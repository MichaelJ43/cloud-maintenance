package awsprovider

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatchlogs"
	"github.com/MichaelJ43/cloud-maintenance/internal/cloud"
)

type logsSvc struct {
	cwl *cloudwatchlogs.Client
}

func (l *logsSvc) ListLogGroups(ctx context.Context, nextToken *string) ([]cloud.LogGroup, *string, error) {
	out, err := l.cwl.DescribeLogGroups(ctx, &cloudwatchlogs.DescribeLogGroupsInput{
		NextToken: nextToken,
		Limit:     aws.Int32(50),
	})
	if err != nil {
		return nil, nil, err
	}
	var res []cloud.LogGroup
	for _, lg := range out.LogGroups {
		r := int32(0)
		if lg.RetentionInDays != nil {
			r = *lg.RetentionInDays
		}
		sb := int64(0)
		if lg.StoredBytes != nil {
			sb = *lg.StoredBytes
		}
		name := ""
		if lg.LogGroupName != nil {
			name = *lg.LogGroupName
		}
		res = append(res, cloud.LogGroup{Name: name, StoredBytes: sb, RetentionDays: r})
	}
	return res, out.NextToken, nil
}
