resource "aws_sns_topic" "violations" {
  name = "${var.name_prefix}-violations"
  tags = local.tags
}

resource "aws_sns_topic_subscription" "violations_email" {
  topic_arn = aws_sns_topic.violations.arn
  protocol  = "email"
  endpoint  = var.notification_email
}
