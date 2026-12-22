variable "aws_region" {
  description = "AWS region to deploy the three-tier infrastructure into."
  type        = string
  default     = "us-east-1"
}

variable "project_name" {
  description = "Project name used for resource naming and tagging."
  type        = string
  default     = "ha-three-tier-aws"
}

variable "environment" {
  description = "Deployment environment name (e.g., dev, staging, prod)."
  type        = string
  default     = "dev"
}

variable "tags" {
  description = "Additional tags applied to all resources."
  type        = map(string)
  default     = {}
}

# ------------------------------------------------------------------------------
# Network Configuration
# ------------------------------------------------------------------------------

variable "vpc_cidr" {
  description = "CIDR block for the VPC."
  type        = string
  default     = "10.0.0.0/16"
}

variable "azs" {
  description = "Optional list of exactly 2 Availability Zones (empty = auto-select first 2 available)."
  type        = list(string)
  default     = []
}

variable "public_subnet_cidrs" {
  description = "CIDR blocks for the 2 public subnets."
  type        = list(string)
  default     = ["10.0.1.0/24", "10.0.2.0/24"]
}

variable "private_app_subnet_cidrs" {
  description = "CIDR blocks for the 2 private application subnets."
  type        = list(string)
  default     = ["10.0.10.0/24", "10.0.11.0/24"]
}

variable "private_db_subnet_cidrs" {
  description = "CIDR blocks for the 2 isolated private database subnets."
  type        = list(string)
  default     = ["10.0.20.0/24", "10.0.21.0/24"]
}

variable "app_port" {
  description = "TCP port the application tier listens on."
  type        = number
  default     = 8080
}

variable "db_port" {
  description = "TCP port the PostgreSQL database listens on."
  type        = number
  default     = 5432
}

# ------------------------------------------------------------------------------
# Data Tier Configuration (no hardcoded secrets)
# ------------------------------------------------------------------------------

variable "db_name" {
  description = "Initial PostgreSQL database name."
  type        = string
  default     = "appdb"
}

variable "db_username" {
  description = "Master username for the RDS PostgreSQL instance."
  type        = string
  default     = "postgres"
}

variable "db_password" {
  description = "Optional master password injected at runtime (e.g., via TF_VAR_db_password). Leave null to let RDS manage the password in AWS Secrets Manager."
  type        = string
  default     = null
  sensitive   = true
}

variable "db_engine_version" {
  description = "PostgreSQL engine version."
  type        = string
  default     = "16"
}

variable "db_instance_class" {
  description = "RDS instance class."
  type        = string
  default     = "db.t3.micro"
}

variable "multi_az" {
  description = "Enable Multi-AZ deployment for RDS PostgreSQL."
  type        = bool
  default     = true
}

variable "db_deletion_protection" {
  description = "Protect the RDS instance from accidental deletion."
  type        = bool
  default     = true
}

variable "skip_final_snapshot" {
  description = "Skip taking a final snapshot when destroying the RDS instance (set false in production)."
  type        = bool
  default     = true
}

variable "s3_bucket_name" {
  description = "Optional explicit globally unique S3 bucket name for attachments/static assets."
  type        = string
  default     = null
}

variable "s3_force_destroy" {
  description = "Allow Terraform to destroy S3 buckets even when they contain objects."
  type        = bool
  default     = false
}

# ------------------------------------------------------------------------------
# Compute Tier Configuration
# ------------------------------------------------------------------------------

variable "certificate_arn" {
  description = "Optional ACM certificate ARN to enable HTTPS (port 443) and HTTP->HTTPS redirect on the ALB."
  type        = string
  default     = null
}

variable "instance_type" {
  description = "EC2 instance type for application servers."
  type        = string
  default     = "t3.micro"
}

variable "ami_id" {
  description = "Optional AMI ID for the Launch Template (null = latest Amazon Linux 2023 x86_64)."
  type        = string
  default     = null
}

variable "key_name" {
  description = "Optional EC2 SSH key pair name."
  type        = string
  default     = null
}

variable "app_image" {
  description = "Optional container image URI (e.g., ECR image) to pull and run on boot."
  type        = string
  default     = null
}

variable "asg_min_size" {
  description = "Minimum number of EC2 instances in the Auto Scaling Group."
  type        = number
  default     = 2
}

variable "asg_desired_capacity" {
  description = "Desired number of EC2 instances in the Auto Scaling Group."
  type        = number
  default     = 2
}

variable "asg_max_size" {
  description = "Maximum number of EC2 instances in the Auto Scaling Group."
  type        = number
  default     = 4
}

variable "extra_env" {
  description = "Additional non-secret environment variables for the application instances."
  type        = map(string)
  default     = {}
}
