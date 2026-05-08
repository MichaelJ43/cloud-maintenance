package repoconfig

import "testing"

func TestDefaultTagsPreview(t *testing.T) {
	yml := `
schema_version: 1
project:
  name: svc
  owner: team
git:
  repo: org/svc
environments:
  - name: preview
    aws_account_id: "111111111111"
    region: us-east-1
    preview: true
`
	d, err := Parse([]byte(yml))
	if err != nil {
		t.Fatal(err)
	}
	tags, err := d.DefaultTags("preview", "42")
	if err != nil {
		t.Fatal(err)
	}
	if tags["GitLink"] != "https://github.com/org/svc/pull/42" {
		t.Fatalf("unexpected GitLink: %#v", tags["GitLink"])
	}
}
