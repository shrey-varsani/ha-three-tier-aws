terraform {
  required_version = ">= 1.5"

  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 5.0"
    }
  }
}

locals {
  name_prefix = "${var.project_name}-${var.environment}"

  common_tags = merge(
    {
      Project     = var.project_name
      Environment = var.environment
      ManagedBy   = "terraform"
    },
    var.tags,
  )
}

data "aws_caller_identity" "current" {}

# ------------------------------------------------------------------------------
# Customer Managed KMS Key (RDS + S3 encryption at rest)
# ------------------------------------------------------------------------------

resource "aws_kms_key" "data" {
  description             = "Customer managed KMS key for RDS PostgreSQL and S3 assets encryption."
  deletion_window_in_days = 10
  enable_key_rotation     = true

  tags = merge(local.common_tags, {
    Name = "${local.name_prefix}-data-kms"
    Tier = "data"
  })
}

resource "aws_kms_alias" "data" {
  name          = "alias/${local.name_prefix}-data"
  target_key_id = aws_kms_key.data.key_id
}

# ------------------------------------------------------------------------------
# Amazon RDS PostgreSQL (Multi-AZ in isolated DB subnets)
# ------------------------------------------------------------------------------

resource "aws_db_subnet_group" "this" {
  name        = "${local.name_prefix}-db-subnet-group"
  description = "Isolated private subnets for RDS PostgreSQL."
  subnet_ids  = var.private_db_subnet_ids

  tags = merge(local.common_tags, {
    Name = "${local.name_prefix}-db-subnet-group"
    Tier = "isolated-db"
  })
}

resource "aws_db_instance" "postgres" {
  identifier = "${local.name_prefix}-postgres"

  engine                                = "postgres"
  engine_version                        = var.db_engine_version
  instance_class                        = var.db_instance_class
  allocated_storage                     = var.db_allocated_storage
  max_allocated_storage                 = var.db_max_allocated_storage
  storage_type                          = "gp3"
  storage_encrypted                     = true
  kms_key_id                            = aws_kms_key.data.arn
  db_name                               = var.db_name
  username                              = var.db_username
  password                              = var.db_password
  manage_master_user_password           = var.db_password == null ? true : null
  port                                  = var.db_port
  iam_database_authentication_enabled   = true
  performance_insights_enabled          = true
  performance_insights_kms_key_id       = aws_kms_key.data.arn
  performance_insights_retention_period = 7

  multi_az               = var.multi_az
  publicly_accessible    = false
  db_subnet_group_name   = aws_db_subnet_group.this.name
  vpc_security_group_ids = [var.db_sg_id]

  backup_retention_period    = var.db_backup_retention_period
  auto_minor_version_upgrade = true
  copy_tags_to_snapshot      = true
  deletion_protection        = var.db_deletion_protection
  skip_final_snapshot        = var.skip_final_snapshot
  final_snapshot_identifier  = var.skip_final_snapshot ? null : "${local.name_prefix}-postgres-final"

  tags = merge(local.common_tags, {
    Name = "${local.name_prefix}-postgres"
    Tier = "isolated-db"
  })
}

# ------------------------------------------------------------------------------
# S3 Access Logging Bucket (SSE-S3 required by AWS for log delivery buckets)
# ------------------------------------------------------------------------------

#trivy:ignore:AWS-0089 Access logging bucket does not log to itself to prevent infinite recursion.
resource "aws_s3_bucket" "assets_logs" {
  bucket_prefix = substr("${local.name_prefix}-assets-logs-", 0, 37)
  force_destroy = var.s3_force_destroy

  tags = merge(local.common_tags, {
    Name = "${local.name_prefix}-assets-logs"
    Tier = "data"
  })
}

resource "aws_s3_bucket_public_access_block" "assets_logs" {
  bucket = aws_s3_bucket.assets_logs.id

  block_public_acls       = true
  block_public_policy     = true
  ignore_public_acls      = true
  restrict_public_buckets = true
}

resource "aws_s3_bucket_ownership_controls" "assets_logs" {
  bucket = aws_s3_bucket.assets_logs.id

  rule {
    object_ownership = "BucketOwnerEnforced"
  }
}

resource "aws_s3_bucket_versioning" "assets_logs" {
  bucket = aws_s3_bucket.assets_logs.id

  versioning_configuration {
    status = "Enabled"
  }
}

#trivy:ignore:AWS-0132 AWS does not support SSE-KMS on S3 server access logging destination buckets.
resource "aws_s3_bucket_server_side_encryption_configuration" "assets_logs" {
  bucket = aws_s3_bucket.assets_logs.id

  rule {
    apply_server_side_encryption_by_default {
      sse_algorithm = "AES256"
    }
  }
}

data "aws_iam_policy_document" "assets_logs_delivery" {
  statement {
    sid    = "AllowS3ServerAccessLogDelivery"
    effect = "Allow"
    principals {
      type        = "Service"
      identifiers = ["logging.s3.amazonaws.com"]
    }
    actions   = ["s3:PutObject"]
    resources = ["${aws_s3_bucket.assets_logs.arn}/assets/*"]

    condition {
      test     = "StringEquals"
      variable = "aws:SourceAccount"
      values   = [data.aws_caller_identity.current.account_id]
    }

    condition {
      test     = "ArnLike"
      variable = "aws:SourceArn"
      values   = [aws_s3_bucket.assets.arn]
    }
  }
}

resource "aws_s3_bucket_policy" "assets_logs" {
  bucket = aws_s3_bucket.assets_logs.id
  policy = data.aws_iam_policy_document.assets_logs_delivery.json
}

# ------------------------------------------------------------------------------
# S3 Bucket for Attachments & Static Assets (Public Access Blocked)
# ------------------------------------------------------------------------------

resource "aws_s3_bucket" "assets" {
  bucket        = var.s3_bucket_name
  bucket_prefix = var.s3_bucket_name == null ? substr("${local.name_prefix}-assets-", 0, 37) : null
  force_destroy = var.s3_force_destroy

  tags = merge(local.common_tags, {
    Name = "${local.name_prefix}-assets"
    Tier = "data"
  })
}

resource "aws_s3_bucket_logging" "assets" {
  bucket        = aws_s3_bucket.assets.id
  target_bucket = aws_s3_bucket.assets_logs.id
  target_prefix = "assets/"
}

resource "aws_s3_bucket_public_access_block" "assets" {
  bucket = aws_s3_bucket.assets.id

  block_public_acls       = true
  block_public_policy     = true
  ignore_public_acls      = true
  restrict_public_buckets = true
}

resource "aws_s3_bucket_ownership_controls" "assets" {
  bucket = aws_s3_bucket.assets.id

  rule {
    object_ownership = "BucketOwnerEnforced"
  }
}

resource "aws_s3_bucket_versioning" "assets" {
  bucket = aws_s3_bucket.assets.id

  versioning_configuration {
    status = "Enabled"
  }
}

resource "aws_s3_bucket_server_side_encryption_configuration" "assets" {
  bucket = aws_s3_bucket.assets.id

  rule {
    apply_server_side_encryption_by_default {
      sse_algorithm     = "aws:kms"
      kms_master_key_id = aws_kms_key.data.arn
    }
    bucket_key_enabled = true
  }
}

# ------------------------------------------------------------------------------
# IAM Role & Instance Profile for EC2 Read/Write Access to S3
# ------------------------------------------------------------------------------

data "aws_iam_policy_document" "ec2_assume_role" {
  statement {
    effect  = "Allow"
    actions = ["sts:AssumeRole"]

    principals {
      type        = "Service"
      identifiers = ["ec2.amazonaws.com"]
    }
  }
}

resource "aws_iam_role" "ec2_app" {
  name               = "${local.name_prefix}-ec2-app-role"
  description        = "IAM role for application EC2 instances with least-privilege S3 access."
  assume_role_policy = data.aws_iam_policy_document.ec2_assume_role.json

  tags = merge(local.common_tags, {
    Name = "${local.name_prefix}-ec2-app-role"
    Tier = "private-app"
  })
}

data "aws_iam_policy_document" "s3_rw" {
  statement {
    sid    = "ListAssetsBucket"
    effect = "Allow"
    actions = [
      "s3:ListBucket",
      "s3:GetBucketLocation",
    ]
    resources = [aws_s3_bucket.assets.arn]
  }

  statement {
    sid    = "ReadWriteAssetsObjects"
    effect = "Allow"
    actions = [
      "s3:GetObject",
      "s3:PutObject",
      "s3:DeleteObject",
    ]
    resources = ["${aws_s3_bucket.assets.arn}/*"]
  }

  statement {
    sid    = "UseAssetsKmsKey"
    effect = "Allow"
    actions = [
      "kms:Decrypt",
      "kms:GenerateDataKey",
    ]
    resources = [aws_kms_key.data.arn]
  }
}

resource "aws_iam_role_policy" "ec2_s3_rw" {
  name   = "${local.name_prefix}-ec2-s3-rw"
  role   = aws_iam_role.ec2_app.id
  policy = data.aws_iam_policy_document.s3_rw.json
}

resource "aws_iam_instance_profile" "ec2_app" {
  name = "${local.name_prefix}-ec2-app-profile"
  role = aws_iam_role.ec2_app.name

  tags = merge(local.common_tags, {
    Name = "${local.name_prefix}-ec2-app-profile"
    Tier = "private-app"
  })
}
