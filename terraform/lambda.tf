locals {
  lambda_env_common = {
    CLOUD_MAINTENANCE_STATE_TABLE   = aws_dynamodb_table.violation_state.name
    CLOUD_MAINTENANCE_SNS_TOPIC_ARN = aws_sns_topic.violations.arn
  }

  lambda_env_enforcer = merge(
    local.lambda_env_common,
    trimspace(var.github_pat_secret_arn) == "" ? {} : {
      CLOUD_MAINTENANCE_GITHUB_SECRET_ARN = var.github_pat_secret_arn
    }
  )
}

resource "aws_lambda_function" "enforcer" {
  function_name = "${var.name_prefix}-enforcer"
  role          = aws_iam_role.enforcer.arn

  runtime       = "provided.al2023"
  architectures = ["arm64"]
  handler       = "bootstrap"

  filename         = var.enforcer_zip_path
  source_code_hash = filebase64sha256(var.enforcer_zip_path)

  timeout     = 300
  memory_size = 512

  environment {
    variables = local.lambda_env_enforcer
  }

  tags = local.tags
}

resource "aws_lambda_function" "config" {
  function_name = "${var.name_prefix}-config"
  role          = aws_iam_role.config.arn

  runtime       = "provided.al2023"
  architectures = ["arm64"]
  handler       = "bootstrap"

  filename         = var.config_zip_path
  source_code_hash = filebase64sha256(var.config_zip_path)

  timeout     = 300
  memory_size = 512

  environment {
    variables = local.lambda_env_common
  }

  tags = local.tags
}
