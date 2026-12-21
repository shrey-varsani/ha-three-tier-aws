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

variable "private_db_subnet_ids" {
  description = "List of isolated private DB subnet IDs (at least 2 across separate AZs for Multi-AZ RDS)."
  type        = list(string)

  validation {
    condition     = length(var.private_db_subnet_ids) >= 2
    error_message = "private_db_subnet_ids must contain at least 2 subnet IDs across separate Availability Zones."
  }
}

variable "db_sg_id" {
  description = "ID of the database security group (db_sg) allowing inbound PostgreSQL traffic from app_sg."
  type        = string
}

# ------------------------------------------------------------------------------
# RDS PostgreSQL Configuration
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
  description = "Optional master password. Leave null to let RDS manage and rotate the password via AWS Secrets Manager."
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
  description = "RDS instance class (e.g., db.t3.micro for low-cost environments)."
  type        = string
  default     = "db.t3.micro"
}

variable "db_allocated_storage" {
  description = "Initial allocated storage in GiB."
  type        = number
  default     = 20

  validation {
    condition     = var.db_allocated_storage >= 20
    error_message = "db_allocated_storage must be at least 20 GiB."
  }
}

variable "db_max_allocated_storage" {
  description = "Upper limit in GiB for RDS storage autoscaling. Set equal to or lower than db_allocated_storage to disable autoscaling."
  type        = number
  default     = 100
}

variable "db_port" {
  description = "TCP port for the PostgreSQL database."
  type        = number
  default     = 5432

  validation {
    condition     = var.db_port >= 1 && var.db_port <= 65535
    error_message = "db_port must be between 1 and 65535."
  }
}

variable "multi_az" {
  description = "Enable Multi-AZ deployment for automatic failover and high availability."
  type        = bool
  default     = true
}

variable "db_backup_retention_period" {
  description = "Number of days to retain automated RDS backups."
  type        = number
  default     = 7
}

variable "db_deletion_protection" {
  description = "Protect the RDS instance from accidental deletion."
  type        = bool
  default     = false
}

variable "skip_final_snapshot" {
  description = "Skip taking a final snapshot when destroying the RDS instance (set false in production)."
  type        = bool
  default     = true
}

# ------------------------------------------------------------------------------
# S3 Bucket Configuration
# ------------------------------------------------------------------------------

variable "s3_bucket_name" {
  description = "Explicit globally unique S3 bucket name. Leave null to auto-generate a unique name using bucket_prefix."
  type        = string
  default     = null
}

variable "s3_force_destroy" {
  description = "Allow Terraform to destroy the S3 bucket even when it contains objects."
  type        = bool
  default     = false
}

variable "tags" {
  description = "Additional tags to apply to all resources."
  type        = map(string)
  default     = {}
}
