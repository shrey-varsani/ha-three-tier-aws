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

# ------------------------------------------------------------------------------
# Network Inputs (from infra/network outputs)
# ------------------------------------------------------------------------------

variable "vpc_id" {
  description = "ID of the VPC where the target group is created."
  type        = string
}

variable "public_subnet_ids" {
  description = "List of public subnet IDs for the Application Load Balancer (at least 2 across AZs)."
  type        = list(string)

  validation {
    condition     = length(var.public_subnet_ids) >= 2
    error_message = "public_subnet_ids must contain at least 2 subnet IDs across separate Availability Zones."
  }
}

variable "private_app_subnet_ids" {
  description = "List of private application subnet IDs for the Auto Scaling Group (at least 2 across AZs)."
  type        = list(string)

  validation {
    condition     = length(var.private_app_subnet_ids) >= 2
    error_message = "private_app_subnet_ids must contain at least 2 subnet IDs across separate Availability Zones."
  }
}

variable "alb_sg_id" {
  description = "ID of the ALB security group (alb_sg)."
  type        = string
}

variable "app_sg_id" {
  description = "ID of the application tier security group (app_sg)."
  type        = string
}

# ------------------------------------------------------------------------------
# Data Tier Inputs (from infra/data outputs)
# ------------------------------------------------------------------------------

variable "iam_instance_profile_name" {
  description = "Name of the IAM instance profile granting EC2 instances access to S3."
  type        = string
}

variable "db_address" {
  description = "Hostname of the RDS PostgreSQL instance (passed as DB_HOST)."
  type        = string
}

variable "db_port" {
  description = "Port of the RDS PostgreSQL instance (passed as DB_PORT)."
  type        = number
  default     = 5432

  validation {
    condition     = var.db_port >= 1 && var.db_port <= 65535
    error_message = "db_port must be between 1 and 65535."
  }
}

variable "db_name" {
  description = "Database name on the RDS PostgreSQL instance (passed as DB_NAME)."
  type        = string
  default     = "appdb"
}

variable "db_username" {
  description = "Master username for the RDS PostgreSQL instance (passed as DB_USER)."
  type        = string
  default     = "postgres"
}

variable "db_password" {
  description = "Optional database password passed as DB_PASSWORD. Leave null when using RDS-managed Secrets Manager."
  type        = string
  default     = null
  sensitive   = true
}

variable "db_master_user_secret_arn" {
  description = "Optional Secrets Manager secret ARN for the RDS master password (passed as DB_SECRET_ARN)."
  type        = string
  default     = null
}

variable "db_sslmode" {
  description = "PostgreSQL SSL mode (passed as DB_SSLMODE)."
  type        = string
  default     = "require"
}

variable "s3_bucket_id" {
  description = "Optional S3 bucket name for attachments/static assets (passed as S3_BUCKET)."
  type        = string
  default     = null
}

# ------------------------------------------------------------------------------
# ALB, Launch Template & Auto Scaling Configuration
# ------------------------------------------------------------------------------

variable "app_port" {
  description = "TCP port the application listens on (target group and SERVER_PORT)."
  type        = number
  default     = 8080

  validation {
    condition     = var.app_port >= 1 && var.app_port <= 65535
    error_message = "app_port must be between 1 and 65535."
  }
}

variable "health_check_path" {
  description = "HTTP path for ALB target group health checks."
  type        = string
  default     = "/health/ready"
}

variable "certificate_arn" {
  description = "Optional ACM certificate ARN to enable HTTPS (port 443) and redirect HTTP (port 80) to HTTPS on the ALB."
  type        = string
  default     = null
}

variable "instance_type" {
  description = "EC2 instance type for application servers."
  type        = string
  default     = "t3.micro"
}

variable "ami_id" {
  description = "Optional AMI ID for the Launch Template. Leave null to use the latest Amazon Linux 2023 x86_64 AMI."
  type        = string
  default     = null
}

variable "key_name" {
  description = "Optional EC2 SSH key pair name."
  type        = string
  default     = null
}

variable "app_image" {
  description = "Optional container image URI (e.g., ECR image) to pull and run on boot via Docker."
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
  description = "Additional environment variables to write into /etc/app/app.env on each instance."
  type        = map(string)
  default     = {}
}

variable "tags" {
  description = "Additional tags to apply to all resources."
  type        = map(string)
  default     = {}
}
