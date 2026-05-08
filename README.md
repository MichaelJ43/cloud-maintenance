# cloud-maintenance

AWS-first, multi-cloud-shaped maintenance tooling: scheduled Lambdas detect policy drift and **notify via SNS email** with DynamoDB-backed backoff/dedupe (no automatic resource mutations).

## What ships in this repo

- **Go Lambdas**
  - `cmd/enforcer`: hourly inventory checks (logs retention expectations, required tags, risky SG ingress patterns, IAM posture signals, preview staleness signals).
  - `cmd/config`: daily account-level posture checks (password policy, account S3 Block Public Access, CloudTrail logging signal, GuardDuty ENABLED signal).
- **Terraform** (`terraform/`): DynamoDB backoff table, SNS topic + email subscription, IAM roles/policies, Lambdas, EventBridge schedules.
- **Standard repo config**
  - `.cloud-maintenance.yaml` schema + examples (`examples/consumer-repo/.cloud-maintenance.yaml`)
  - `terraform/modules/repo-config`: emits `default_tags` from that YAML
  - `actions/load-config`: GitHub composite action that parses YAML using Ruby stdlib (no extra deps)

## Deploying Terraform without committing secrets

Do **not** commit notification email addresses in `terraform.tfvars`.

GitHub Actions can inject the sensitive Terraform variable using a repo secret:

```yaml
env:
  TF_VAR_notification_email: ${{ secrets.CLOUD_MAINTENANCE_NOTIFICATION_EMAIL }}
```

Recommended repository secret name: **`CLOUD_MAINTENANCE_NOTIFICATION_EMAIL`**.

Then run Terraform from CI with normal AWS credentials (`aws-actions/configure-aws-credentials`) plus:

```bash
terraform -chdir=terraform apply \
  -var="github_pat_secret_arn=${GITHUB_PAT_SECRET_ARN}"
```

Notes:

- After `apply`, AWS sends an **SNS email confirmation** to `notification_email`. You must confirm once per topic/endpoint pair.
- Lambda environment variables set automatically:
  - `CLOUD_MAINTENANCE_STATE_TABLE`
  - `CLOUD_MAINTENANCE_SNS_TOPIC_ARN`
  - optional `CLOUD_MAINTENANCE_GITHUB_SECRET_ARN` (from Terraform var `github_pat_secret_arn`)

## Local build

```bash
go test ./...
make package
```

Produces:

- `dist/enforcer.zip`
- `dist/config.zip`

## Terraform apply (local)

```bash
make package
cd terraform
terraform init
TF_VAR_notification_email='you@example.com' terraform apply
```

## Configuration

Default behavioral YAML is embedded at `internal/config/default.yaml`. You can merge overrides via:

- `CLOUD_MAINTENANCE_CONFIG_PATH` pointing at an additional YAML file on the Lambda filesystem (usually baked into future container/image workflows), and/or
- Terraform-driven environment variables like `CLOUD_MAINTENANCE_GITHUB_SECRET_ARN`.

## Preview stale detection (`preview.stale`)

Resources tagged `Preview=true` with `GitLink` shaped like `https://github.com/org/repo/pull/123` are checked against the GitHub API using a PAT stored in Secrets Manager (recommended scopes: read access to that repo’s pull requests).

## Anti-spam notifications

Each violation fingerprint gets exponential backoff metadata stored in DynamoDB (`*-violation-state`). SNS publishes **at most one digest message per Lambda invocation** for eligible fingerprints.

## Module path / versioning

Go module: `github.com/MichaelJ43/cloud-maintenance`.

Terraform consumers should pin `ref=` on git sources to a tag or SHA.
