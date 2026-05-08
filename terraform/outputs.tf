output "sns_topic_arn" {
  value       = aws_sns_topic.violations.arn
  description = "Publish violations digest topic ARN (Lambdas use env automatically)."
}

output "dynamodb_table_name" {
  value       = aws_dynamodb_table.violation_state.name
  description = "Backoff / dedupe table used by Lambdas."
}

output "enforcer_lambda_arn" {
  value = aws_lambda_function.enforcer.arn
}

output "config_lambda_arn" {
  value = aws_lambda_function.config.arn
}
