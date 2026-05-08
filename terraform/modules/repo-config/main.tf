locals {
  doc = yamldecode(file(var.path))
  env = one([
    for e in local.doc.environments : e
    if e.name == var.environment
  ])

  git_repo = local.doc.git.repo
  preview  = try(local.env.preview, false)

  cost_center_tags = trimspace(try(local.doc.project.cost_center, "")) == "" ? {} : {
    CostCenter = local.doc.project.cost_center
  }

  base_tags = merge(
    {
      Project     = local.doc.project.name
      Owner       = local.doc.project.owner
      ManagedBy   = try(local.doc.git.managed_by, "terraform")
      Environment = local.env.name
    },
    local.cost_center_tags,
    try(local.doc.extra_tags, {})
  )

  git_link = local.preview ? (
    trimspace(var.pr_number) == "" ? "" : format("https://github.com/%s/pull/%s", local.git_repo, var.pr_number)
  ) : format("https://github.com/%s", local.git_repo)

  preview_tags = local.preview ? merge(
    { Preview = "true" },
    trimspace(var.pr_number) == "" ? {} : { GitLink = local.git_link }
  ) : { GitLink = local.git_link }
}

output "default_tags" {
  value       = merge(local.base_tags, local.preview_tags)
  description = "Suggested AWS provider default_tags map."
}

output "project" {
  value = local.doc.project.name
}

output "environment" {
  value = local.env.name
}

output "is_preview" {
  value = local.preview
}
