package rules

import (
	"context"
	"fmt"
	"strings"

	"github.com/MichaelJ43/cloud-maintenance/internal/cloud"
	"github.com/MichaelJ43/cloud-maintenance/internal/config"
)

func EvalSGIngress(ctx context.Context, p cloud.Provider, root *config.Root) ([]Violation, error) {
	var violations []Violation
	var token *string
	for {
		sgs, nt, err := p.SecurityGroups().DescribeSecurityGroups(ctx, token)
		if err != nil {
			return violations, err
		}
		for _, sg := range sgs {
			for _, rule := range root.Enforcer.SGDenyIngress {
				if hit := matchDenyRule(sg, rule); hit != "" {
					violations = append(violations, Violation{
						Rule:     "sg.ingress",
						Resource: sg.ID,
						Summary:  fmt.Sprintf("security group %s (%s): %s", sg.Name, sg.ID, hit),
						Detail:   "Remove or tighten ingress rules that match the deny patterns in central config.",
					})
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

func matchDenyRule(sg cloud.SecurityGroup, deny config.SGDenyRule) string {
	proto := strings.TrimSpace(deny.Protocol)
	for _, perm := range sg.Ingress {
		for _, cidr := range perm.CIDRs {
			if cidr != deny.CIDR {
				continue
			}
			if proto != "" && proto != "-1" && strings.TrimSpace(perm.Protocol) != proto {
				continue
			}
			if deny.Protocol == "-1" && strings.TrimSpace(perm.Protocol) != "-1" {
				continue
			}
			if deny.Protocol == "-1" && strings.TrimSpace(perm.Protocol) == "-1" {
				return fmt.Sprintf("denied broad ingress from %s (all traffic)", cidr)
			}
			if len(deny.Ports) == 0 {
				return fmt.Sprintf("denied ingress from %s", cidr)
			}
			for _, port := range deny.Ports {
				if portInRange(port, perm.FromPort, perm.ToPort) || strings.TrimSpace(perm.Protocol) == "-1" {
					return fmt.Sprintf("denied ingress from %s on port %d", cidr, port)
				}
			}
		}
	}
	return ""
}

func portInRange(port int32, from, to int32) bool {
	if from == -1 && to == -1 {
		return true
	}
	return port >= from && port <= to
}
