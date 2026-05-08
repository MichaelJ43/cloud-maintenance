## repo-config Terraform module

Reads `.cloud-maintenance.yaml` and outputs `default_tags` suitable for `provider "aws" { default_tags { tags = ... } }`.

Example:

```hcl
module "repo_config" {
  source      = "git::https://github.com/MichaelJ43/cloud-maintenance.git//terraform/modules/repo-config?ref=main"
  path        = "${path.module}/../.cloud-maintenance.yaml"
  environment = var.environment
  pr_number   = var.preview_pr_number
}

provider "aws" {
  region = var.aws_region
  default_tags {
    tags = module.repo_config.default_tags
  }
}
```
