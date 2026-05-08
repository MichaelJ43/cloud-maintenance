resource "aws_cloudwatch_event_rule" "enforcer_hourly" {
  name                = "${var.name_prefix}-enforcer-hourly"
  schedule_expression = "rate(1 hour)"
  tags                = local.tags
}

resource "aws_cloudwatch_event_rule" "config_daily" {
  name                = "${var.name_prefix}-config-daily"
  schedule_expression = "rate(1 day)"
  tags                = local.tags
}

resource "aws_cloudwatch_event_target" "enforcer" {
  rule      = aws_cloudwatch_event_rule.enforcer_hourly.name
  target_id = "lambda"
  arn       = aws_lambda_function.enforcer.arn
}

resource "aws_cloudwatch_event_target" "config" {
  rule      = aws_cloudwatch_event_rule.config_daily.name
  target_id = "lambda"
  arn       = aws_lambda_function.config.arn
}

resource "aws_lambda_permission" "enforcer_events" {
  statement_id  = "AllowCloudWatchInvokeEnforcer"
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.enforcer.function_name
  principal     = "events.amazonaws.com"
  source_arn    = aws_cloudwatch_event_rule.enforcer_hourly.arn
}

resource "aws_lambda_permission" "config_events" {
  statement_id  = "AllowCloudWatchInvokeConfig"
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.config.function_name
  principal     = "events.amazonaws.com"
  source_arn    = aws_cloudwatch_event_rule.config_daily.arn
}
