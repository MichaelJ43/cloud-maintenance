resource "aws_dynamodb_table" "violation_state" {
  name         = "${var.name_prefix}-violation-state"
  billing_mode = "PAY_PER_REQUEST"
  hash_key     = "fingerprint"

  attribute {
    name = "fingerprint"
    type = "S"
  }

  tags = local.tags
}
