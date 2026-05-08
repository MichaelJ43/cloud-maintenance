variable "aws_region" {
  type        = string
  description = "AWS region where Lambdas and supporting resources are created."
  default     = "us-east-1"
}

variable "name_prefix" {
  type        = string
  description = "Prefix for resource names."
  default     = "cloud-maintenance"
}

variable "notification_email" {
  type        = string
  description = "Email address subscribed to the violations SNS topic (confirm subscription in inbox). Set via TF_VAR_notification_email from a GitHub Actions secret in CI; do not commit."
  sensitive   = true
}

variable "enforcer_zip_path" {
  type        = string
  description = "Path to enforcer Lambda zip (bootstrap binary named bootstrap)."
  default     = "../dist/enforcer.zip"
}

variable "config_zip_path" {
  type        = string
  description = "Path to config checker Lambda zip (bootstrap binary named bootstrap)."
  default     = "../dist/config.zip"
}

variable "github_pat_secret_arn" {
  type        = string
  description = "Optional Secrets Manager secret ARN holding a GitHub PAT for preview.stale."
  default     = ""
}
