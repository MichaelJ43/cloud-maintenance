package notify

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/aws/aws-sdk-go-v2/service/sns"

	"github.com/MichaelJ43/cloud-maintenance/internal/config"
	"github.com/MichaelJ43/cloud-maintenance/internal/rules"
)

type violationState struct {
	Fingerprint    string `dynamodb:"fingerprint"`
	LastSentAt     int64  `dynamodb:"last_sent_at"`
	NotifyCount    int64  `dynamodb:"notify_count"`
	NextEligibleAt int64  `dynamodb:"next_eligible_at"`
}

// Notifier batches violation emails through SNS with DynamoDB-backed backoff.
type Notifier struct {
	sns    *sns.Client
	ddb    *dynamodb.Client
	table  string
	topic  string
	cfg    config.NotificationsConfig
	runID  string
}

func NewFromEnv(ctx context.Context, snsClient *sns.Client, ddbClient *dynamodb.Client, root *config.Root) (*Notifier, error) {
	_ = ctx
	table := strings.TrimSpace(os.Getenv("CLOUD_MAINTENANCE_STATE_TABLE"))
	if table == "" {
		return nil, fmt.Errorf("CLOUD_MAINTENANCE_STATE_TABLE is required")
	}
	topic := strings.TrimSpace(root.Notifications.SNSTopicARN)
	if topic == "" {
		topic = strings.TrimSpace(os.Getenv("CLOUD_MAINTENANCE_SNS_TOPIC_ARN"))
	}
	if topic == "" {
		return nil, fmt.Errorf("notifications sns_topic_arn is required (config or CLOUD_MAINTENANCE_SNS_TOPIC_ARN)")
	}
	return &Notifier{
		sns:   snsClient,
		ddb:   ddbClient,
		table: table,
		topic: topic,
		cfg:   root.Notifications,
		runID: time.Now().UTC().Format(time.RFC3339Nano),
	}, nil
}

func Fingerprint(v rules.Violation) string {
	h := sha256.Sum256([]byte(strings.Join([]string{v.Rule, v.Resource, v.Summary}, "|")))
	return hex.EncodeToString(h[:])
}

func (n *Notifier) SendViolations(ctx context.Context, violations []rules.Violation) error {
	if len(violations) == 0 {
		return nil
	}

	max := n.cfg.DigestMaxItems
	if max <= 0 {
		max = 50
	}

	var eligible []rules.Violation
	for _, v := range violations {
		fp := Fingerprint(v)
		ok, err := n.shouldNotify(ctx, fp)
		if err != nil {
			return err
		}
		if ok {
			eligible = append(eligible, v)
		}
	}
	if len(eligible) > max {
		eligible = eligible[:max]
	}

	if len(eligible) == 0 {
		return nil
	}

	var b strings.Builder
	fmt.Fprintf(&b, "cloud-maintenance violations (%d/%d shown)\n", len(eligible), len(violations))
	fmt.Fprintf(&b, "run=%s\n\n", n.runID)
	for _, v := range eligible {
		fmt.Fprintf(&b, "- [%s] %s\n  resource=%s\n  detail=%s\n\n", v.Rule, v.Summary, v.Resource, v.Detail)
	}
	if len(violations) > len(eligible) {
		fmt.Fprintf(&b, "...truncated; increase digest_max_items or inspect CloudWatch Logs.\n")
	}

	_, err := n.sns.Publish(ctx, &sns.PublishInput{
		TopicArn: aws.String(n.topic),
		Subject:  aws.String(fmt.Sprintf("cloud-maintenance: %d violations", len(eligible))),
		Message:  aws.String(b.String()),
	})
	if err != nil {
		return err
	}

	now := time.Now().Unix()
	for _, v := range eligible {
		fp := Fingerprint(v)
		if err := n.markSent(ctx, fp, now); err != nil {
			return err
		}
	}
	return nil
}

func (n *Notifier) shouldNotify(ctx context.Context, fingerprint string) (bool, error) {
	out, err := n.ddb.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(n.table),
		Key: map[string]types.AttributeValue{
			"fingerprint": &types.AttributeValueMemberS{Value: fingerprint},
		},
		ConsistentRead: aws.Bool(true),
	})
	if err != nil {
		return false, err
	}
	if out.Item == nil {
		return true, nil
	}
	var st violationState
	if err := attributevalue.UnmarshalMap(out.Item, &st); err != nil {
		return true, nil
	}
	if st.NextEligibleAt <= 0 {
		return true, nil
	}
	return time.Now().Unix() >= st.NextEligibleAt, nil
}

func (n *Notifier) markSent(ctx context.Context, fingerprint string, nowUnix int64) error {
	out, err := n.ddb.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(n.table),
		Key: map[string]types.AttributeValue{
			"fingerprint": &types.AttributeValueMemberS{Value: fingerprint},
		},
	})
	if err != nil {
		return err
	}
	count := int64(0)
	if out.Item != nil {
		var st violationState
		_ = attributevalue.UnmarshalMap(out.Item, &st)
		count = st.NotifyCount
	}
	nextCount := count + 1
	wait := nextBackoff(n.cfg.Backoff, count)
	nextEligible := nowUnix + int64(wait.Seconds())

	item := violationState{
		Fingerprint:    fingerprint,
		LastSentAt:     nowUnix,
		NotifyCount:    nextCount,
		NextEligibleAt: nextEligible,
	}
	av, err := attributevalue.MarshalMap(item)
	if err != nil {
		return err
	}
	_, err = n.ddb.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(n.table),
		Item:      av,
	})
	return err
}

func nextBackoff(cfg config.BackoffConfig, notifyCount int64) time.Duration {
	base := cfg.BaseDelay.Duration
	maxd := cfg.MaxDelay.Duration
	cap := cfg.ExponentCap
	if base <= 0 {
		base = time.Hour
	}
	if maxd <= 0 {
		maxd = 7 * 24 * time.Hour
	}
	exp := notifyCount
	if cap > 0 && exp > int64(cap) {
		exp = int64(cap)
	}
	shift := uint(exp)
	if shift > 30 {
		shift = 30
	}
	d := base * time.Duration(uint64(1)<<shift)
	if d > maxd {
		d = maxd
	}
	if d < base {
		d = base
	}
	return d
}
