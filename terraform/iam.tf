data "aws_iam_policy_document" "lambda_assume" {
  statement {
    actions = ["sts:AssumeRole"]
    principals {
      type        = "Service"
      identifiers = ["lambda.amazonaws.com"]
    }
  }
}

resource "aws_iam_role" "enforcer" {
  name               = "${var.name_prefix}-enforcer"
  assume_role_policy = data.aws_iam_policy_document.lambda_assume.json
  tags               = local.tags
}

resource "aws_iam_role" "config" {
  name               = "${var.name_prefix}-config"
  assume_role_policy = data.aws_iam_policy_document.lambda_assume.json
  tags               = local.tags
}

resource "aws_iam_role_policy_attachment" "enforcer_logs" {
  role       = aws_iam_role.enforcer.name
  policy_arn = "arn:aws:iam::aws:policy/service-role/AWSLambdaBasicExecutionRole"
}

resource "aws_iam_role_policy_attachment" "config_logs" {
  role       = aws_iam_role.config.name
  policy_arn = "arn:aws:iam::aws:policy/service-role/AWSLambdaBasicExecutionRole"
}

data "aws_iam_policy_document" "enforcer_inline" {
  statement {
    sid = "ReadAWSInventory"
    actions = [
      "logs:DescribeLogGroups",
      "tag:GetResources",
      "resourcegroupstaggingapi:GetResources",
      "ec2:DescribeSecurityGroups",
      "iam:ListRoles",
      "iam:ListRolePolicies",
      "iam:GetRolePolicy",
      "iam:ListAttachedRolePolicies",
      "iam:GetPolicy",
      "iam:GetPolicyVersion",
    ]
    resources = ["*"]
  }

  statement {
    sid       = "PublishViolations"
    actions   = ["sns:Publish"]
    resources = [aws_sns_topic.violations.arn]
  }

  statement {
    sid = "BackoffTable"
    actions = [
      "dynamodb:GetItem",
      "dynamodb:PutItem",
      "dynamodb:UpdateItem",
      "dynamodb:DeleteItem",
    ]
    resources = [aws_dynamodb_table.violation_state.arn]
  }

  dynamic "statement" {
    for_each = trimspace(var.github_pat_secret_arn) == "" ? [] : [var.github_pat_secret_arn]
    content {
      sid       = "ReadGitHubPAT"
      actions   = ["secretsmanager:GetSecretValue"]
      resources = [statement.value]
    }
  }
}

data "aws_iam_policy_document" "config_inline" {
  statement {
    sid = "AccountPostureRead"
    actions = [
      "iam:GetAccountPasswordPolicy",
      "sts:GetCallerIdentity",
      "cloudtrail:DescribeTrails",
      "cloudtrail:GetTrailStatus",
      "guardduty:ListDetectors",
      "guardduty:GetDetector",
      "s3:GetAccountPublicAccessBlock",
      "s3control:GetPublicAccessBlock",
    ]
    resources = ["*"]
  }

  statement {
    sid       = "PublishViolations"
    actions   = ["sns:Publish"]
    resources = [aws_sns_topic.violations.arn]
  }

  statement {
    sid = "BackoffTable"
    actions = [
      "dynamodb:GetItem",
      "dynamodb:PutItem",
      "dynamodb:UpdateItem",
      "dynamodb:DeleteItem",
    ]
    resources = [aws_dynamodb_table.violation_state.arn]
  }
}

resource "aws_iam_role_policy" "enforcer" {
  name   = "${var.name_prefix}-enforcer"
  role   = aws_iam_role.enforcer.id
  policy = data.aws_iam_policy_document.enforcer_inline.json
}

resource "aws_iam_role_policy" "config" {
  name   = "${var.name_prefix}-config"
  role   = aws_iam_role.config.id
  policy = data.aws_iam_policy_document.config_inline.json
}
