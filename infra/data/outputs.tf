# ------------------------------------------------------------------------------
# RDS PostgreSQL Outputs
# ------------------------------------------------------------------------------

output "db_instance_id" {
  description = "Identifier of the RDS PostgreSQL instance."
  value       = aws_db_instance.postgres.id
}

output "db_instance_arn" {
  description = "ARN of the RDS PostgreSQL instance."
  value       = aws_db_instance.postgres.arn
}

output "db_endpoint" {
  description = "Connection endpoint (host:port) for the RDS PostgreSQL instance."
  value       = aws_db_instance.postgres.endpoint
}

output "db_address" {
  description = "Hostname of the RDS PostgreSQL instance."
  value       = aws_db_instance.postgres.address
}

output "db_port" {
  description = "Port the RDS PostgreSQL instance listens on."
  value       = aws_db_instance.postgres.port
}

output "db_name" {
  description = "Name of the initial PostgreSQL database."
  value       = aws_db_instance.postgres.db_name
}

output "db_subnet_group_name" {
  description = "Name of the DB subnet group."
  value       = aws_db_subnet_group.this.name
}

output "db_master_user_secret_arn" {
  description = "ARN of the AWS Secrets Manager secret containing the RDS master password (null if db_password was provided directly)."
  value       = try(aws_db_instance.postgres.master_user_secret[0].secret_arn, null)
}

# ------------------------------------------------------------------------------
# S3 Bucket Outputs
# ------------------------------------------------------------------------------

output "s3_bucket_id" {
  description = "Name (ID) of the S3 bucket for attachments and static assets."
  value       = aws_s3_bucket.assets.id
}

output "s3_bucket_arn" {
  description = "ARN of the S3 bucket for attachments and static assets."
  value       = aws_s3_bucket.assets.arn
}

output "s3_bucket_domain_name" {
  description = "Regional domain name of the S3 bucket."
  value       = aws_s3_bucket.assets.bucket_regional_domain_name
}

# ------------------------------------------------------------------------------
# IAM Outputs
# ------------------------------------------------------------------------------

output "iam_role_name" {
  description = "Name of the EC2 application IAM role."
  value       = aws_iam_role.ec2_app.name
}

output "iam_role_arn" {
  description = "ARN of the EC2 application IAM role."
  value       = aws_iam_role.ec2_app.arn
}

output "iam_instance_profile_name" {
  description = "Name of the IAM instance profile to attach to EC2 instances / Launch Templates."
  value       = aws_iam_instance_profile.ec2_app.name
}

output "iam_instance_profile_arn" {
  description = "ARN of the IAM instance profile."
  value       = aws_iam_instance_profile.ec2_app.arn
}
