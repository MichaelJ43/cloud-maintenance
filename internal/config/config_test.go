package config

import (
	"strings"
	"testing"
)

func TestParseMinimalYAML(t *testing.T) {
	yml := `
notifications:
  sns_topic_arn: arn:aws:sns:us-east-1:123456789012:test
enforcer:
  rules_enabled: [logs.retention]
account_checker:
  rules_enabled: [account.password_policy]
`
	r, err := ParseRootFromReader(strings.NewReader(yml))
	if err != nil {
		t.Fatal(err)
	}
	if r.Notifications.SNSTopicARN == "" {
		t.Fatal("expected sns topic")
	}
	if len(r.Enforcer.RulesEnabled) != 1 {
		t.Fatalf("rules: %#v", r.Enforcer.RulesEnabled)
	}
}
