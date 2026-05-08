locals {
  tags = {
    ManagedBy = "terraform"
    Project   = var.name_prefix
  }
}
