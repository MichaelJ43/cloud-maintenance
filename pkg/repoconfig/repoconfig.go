package repoconfig

import (
	"fmt"
	"io"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

// Doc is the standardized per-repository configuration consumed by Terraform/GitHub Actions tooling.
type Doc struct {
	SchemaVersion int `yaml:"schema_version"`

	Project struct {
		Name       string `yaml:"name"`
		Owner      string `yaml:"owner"`
		CostCenter string `yaml:"cost_center"`
	} `yaml:"project"`

	Git struct {
		Repo      string `yaml:"repo"`       // "org/name"
		ManagedBy string `yaml:"managed_by"` // e.g. terraform
	} `yaml:"git"`

	Environments []Environment `yaml:"environments"`

	ExtraTags map[string]string `yaml:"extra_tags"`
}

type Environment struct {
	Name           string `yaml:"name"`
	AWSAccountID   string `yaml:"aws_account_id"`
	Region         string `yaml:"region"`
	Preview        bool   `yaml:"preview"`
}

// Load parses a .cloud-maintenance.yaml file from disk.
func Load(path string) (*Doc, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Parse(b)
}

// Parse parses YAML bytes into Doc.
func Parse(b []byte) (*Doc, error) {
	var d Doc
	if err := yaml.Unmarshal(b, &d); err != nil {
		return nil, err
	}
	if strings.TrimSpace(d.Project.Name) == "" {
		return nil, fmt.Errorf("repoconfig: project.name is required")
	}
	if strings.TrimSpace(d.Git.ManagedBy) == "" {
		d.Git.ManagedBy = "terraform"
	}
	return &d, nil
}

// ParseReader parses YAML from r.
func ParseReader(r io.Reader) (*Doc, error) {
	var buf strings.Builder
	if _, err := io.Copy(&buf, r); err != nil {
		return nil, err
	}
	return Parse([]byte(buf.String()))
}

// DefaultTags computes AWS provider default_tags for a named environment.
func (d *Doc) DefaultTags(envName string, prNumber string) (map[string]string, error) {
	var chosen *Environment
	for i := range d.Environments {
		if strings.EqualFold(d.Environments[i].Name, envName) {
			chosen = &d.Environments[i]
			break
		}
	}
	if chosen == nil {
		return nil, fmt.Errorf("repoconfig: unknown environment %q", envName)
	}
	tags := map[string]string{
		"Project":     d.Project.Name,
		"Owner":       d.Project.Owner,
		"ManagedBy":   d.Git.ManagedBy,
		"Environment": chosen.Name,
	}
	if strings.TrimSpace(d.Project.CostCenter) != "" {
		tags["CostCenter"] = d.Project.CostCenter
	}
	for k, v := range d.ExtraTags {
		tags[k] = v
	}
	if chosen.Preview {
		tags["Preview"] = "true"
		if strings.TrimSpace(prNumber) != "" && strings.TrimSpace(d.Git.Repo) != "" {
			tags["GitLink"] = fmt.Sprintf("https://github.com/%s/pull/%s", strings.TrimSpace(d.Git.Repo), strings.TrimSpace(prNumber))
		}
	} else if strings.TrimSpace(d.Git.Repo) != "" {
		tags["GitLink"] = fmt.Sprintf("https://github.com/%s", strings.TrimSpace(d.Git.Repo))
	}
	return tags, nil
}
