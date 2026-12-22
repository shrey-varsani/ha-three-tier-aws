# ------------------------------------------------------------------------------
# Network Outputs
# ------------------------------------------------------------------------------

output "vpc_id" {
  description = "ID of the VPC."
  value       = module.network.vpc_id
}

output "public_subnet_ids" {
  description = "IDs of the 2 public subnets."
  value       = module.network.public_subnet_ids
}

output "private_app_subnet_ids" {
  description = "IDs of the 2 private application subnets."
  value       = module.network.private_app_subnet_ids
}

output "private_db_subnet_ids" {
  description = "IDs of the 2 isolated private database subnets."
  value       = module.network.private_db_subnet_ids
}

output "alb_sg_id" {
  description = "ID of the ALB security group."
  value       = module.network.alb_sg_id
}

output "app_sg_id" {
  description = "ID of the application tier security group."
  value       = module.network.app_sg_id
}

output "db_sg_id" {
  description = "ID of the database tier security group."
  value       = module.network.db_sg_id
}

# ------------------------------------------------------------------------------
# Data Tier Outputs
# ------------------------------------------------------------------------------

output "db_endpoint" {
  description = "Connection endpoint (host:port) for the RDS PostgreSQL instance."
  value       = module.data.db_endpoint
}

output "db_address" {
  description = "Hostname of the RDS PostgreSQL instance."
  value       = module.data.db_address
}

output "db_port" {
  description = "Port the RDS PostgreSQL instance listens on."
  value       = module.data.db_port
}

output "db_name" {
  description = "Initial PostgreSQL database name."
  value       = module.data.db_name
}

output "db_master_user_secret_arn" {
  description = "ARN of the AWS Secrets Manager secret containing the RDS master password (null if db_password was provided externally)."
  value       = module.data.db_master_user_secret_arn
}

output "s3_bucket_id" {
  description = "Name (ID) of the S3 bucket for attachments and static assets."
  value       = module.data.s3_bucket_id
}

output "s3_bucket_arn" {
  description = "ARN of the S3 bucket for attachments and static assets."
  value       = module.data.s3_bucket_arn
}

output "iam_instance_profile_name" {
  description = "Name of the IAM instance profile attached to application EC2 instances."
  value       = module.data.iam_instance_profile_name
}

# ------------------------------------------------------------------------------
# Compute Tier Outputs
# ------------------------------------------------------------------------------

output "alb_dns_name" {
  description = "DNS name of the Application Load Balancer."
  value       = module.compute.alb_dns_name
}

output "alb_arn" {
  description = "ARN of the Application Load Balancer."
  value       = module.compute.alb_arn
}

output "alb_zone_id" {
  description = "Canonical hosted zone ID of the Application Load Balancer."
  value       = module.compute.alb_zone_id
}

output "target_group_arn" {
  description = "ARN of the application Target Group."
  value       = module.compute.target_group_arn
}

output "autoscaling_group_name" {
  description = "Name of the application Auto Scaling Group."
  value       = module.compute.autoscaling_group_name
}

output "autoscaling_group_arn" {
  description = "ARN of the application Auto Scaling Group."
  value       = module.compute.autoscaling_group_arn
}
