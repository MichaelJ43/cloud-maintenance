variable "path" {
  type        = string
  description = "Path to .cloud-maintenance.yaml"
}

variable "environment" {
  type        = string
  description = "Environment name within the YAML environments list."
}

variable "pr_number" {
  type        = string
  description = "Optional PR number for preview environments (sets GitLink)."
  default     = ""
}
