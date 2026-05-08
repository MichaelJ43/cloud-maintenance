package rules

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/MichaelJ43/cloud-maintenance/internal/cloud"
	"github.com/MichaelJ43/cloud-maintenance/internal/config"
)

func EvalIAMPolicies(ctx context.Context, p cloud.Provider, root *config.Root) ([]Violation, error) {
	var violations []Violation
	cfg := root.Enforcer.IAMDeny
	allow := map[string]struct{}{}
	for _, r := range cfg.AllowlistRoles {
		allow[r] = struct{}{}
	}

	var token *string
	for {
		roles, nt, err := p.IAM().ListRoles(ctx, token)
		if err != nil {
			return violations, err
		}
		for _, role := range roles {
			if _, ok := allow[role.Name]; ok {
				continue
			}
			if strings.HasPrefix(role.Path, "/aws-service-role/") {
				continue
			}

			inlineNames, err := p.IAM().ListInlinePolicies(ctx, role.Name)
			if err != nil {
				return violations, fmt.Errorf("list inline policies %s: %w", role.Name, err)
			}

			if cfg.InlinePolicies && len(inlineNames) > 0 {
				violations = append(violations, Violation{
					Rule:     "iam.policies",
					Resource: role.ARN,
					Summary:  fmt.Sprintf("role %s has inline policies: %s", role.Name, strings.Join(inlineNames, ", ")),
					Detail:   "Prefer AWS-managed or customer-managed policies attached to roles instead of inline policies.",
				})
			}

			if cfg.WildcardActions {
				for _, pn := range inlineNames {
					doc, err := p.IAM().GetInlinePolicyDocument(ctx, role.Name, pn)
					if err != nil {
						return violations, err
					}
					if hasWildcardAdmin(doc) {
						violations = append(violations, Violation{
							Rule:     "iam.policies",
							Resource: role.ARN,
							Summary:  fmt.Sprintf("inline policy %s on role %s appears to allow overly broad actions", pn, role.Name),
							Detail:   "Review IAM policy statements for '*' actions with '*' resources.",
						})
					}
				}
				attached, err := p.IAM().ListAttachedPolicies(ctx, role.Name)
				if err != nil {
					return violations, err
				}
				for _, arn := range attached {
					doc, err := p.IAM().GetAttachedPolicyDocument(ctx, arn)
					if err != nil || strings.TrimSpace(doc) == "" {
						continue
					}
					if hasWildcardAdmin(doc) {
						violations = append(violations, Violation{
							Rule:     "iam.policies",
							Resource: role.ARN,
							Summary:  fmt.Sprintf("attached policy %s on role %s appears to allow overly broad actions", arn, role.Name),
							Detail:   "Tighten customer-managed policies; avoid '*' Action with '*' Resource.",
						})
					}
				}
			}
		}
		token = nt
		if token == nil {
			break
		}
	}
	return violations, nil
}

func hasWildcardAdmin(doc string) bool {
	var payload struct {
		Statement json.RawMessage `json:"Statement"`
	}
	if err := json.Unmarshal([]byte(doc), &payload); err != nil {
		return false
	}

	var single map[string]json.RawMessage
	if err := json.Unmarshal(payload.Statement, &single); err == nil && len(single) > 0 {
		return statementWild(single)
	}
	var arr []map[string]json.RawMessage
	if err := json.Unmarshal(payload.Statement, &arr); err != nil {
		return false
	}
	for _, st := range arr {
		if statementWild(st) {
			return true
		}
	}
	return false
}

func statementWild(st map[string]json.RawMessage) bool {
	effect := ""
	if raw, ok := st["Effect"]; ok {
		var s string
		_ = json.Unmarshal(raw, &s)
		effect = strings.ToUpper(strings.TrimSpace(s))
	}
	if effect != "" && effect != "ALLOW" {
		return false
	}

	var resources interface{}
	if raw, ok := st["Resource"]; ok {
		_ = json.Unmarshal(raw, &resources)
	}
	resWild := resourceWildcard(resources)

	actionWild := false
	if raw, ok := st["Action"]; ok {
		var s string
		if err := json.Unmarshal(raw, &s); err == nil {
			actionWild = actionStringWild(s)
		} else {
			var ss []string
			if err := json.Unmarshal(raw, &ss); err == nil {
				for _, a := range ss {
					if actionStringWild(a) {
						actionWild = true
						break
					}
				}
			}
		}
	}

	return actionWild && resWild
}

func actionStringWild(a string) bool {
	a = strings.TrimSpace(a)
	return a == "*" || a == "*:*" || strings.HasSuffix(a, ":*")
}

func resourceWildcard(v interface{}) bool {
	switch t := v.(type) {
	case string:
		return strings.TrimSpace(t) == "*"
	case []interface{}:
		for _, x := range t {
			if s, ok := x.(string); ok && strings.TrimSpace(s) == "*" {
				return true
			}
		}
	}
	return false
}
