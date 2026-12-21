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

variable "vpc_cidr" {
  description = "CIDR block for the VPC."
  type        = string
  default     = "10.0.0.0/16"

  validation {
    condition     = can(cidrhost(var.vpc_cidr, 0))
    error_message = "vpc_cidr must be a valid IPv4 CIDR block."
  }
}

variable "azs" {
  description = "List of exactly 2 Availability Zones. If empty, the first 2 available AZs in the active region are selected automatically."
  type        = list(string)
  default     = []

  validation {
    condition     = length(var.azs) == 0 || length(var.azs) == 2
    error_message = "azs must be empty (for automatic selection) or contain exactly 2 Availability Zones."
  }
}

variable "public_subnet_cidrs" {
  description = "CIDR blocks for the 2 public subnets (ALB and NAT Gateway)."
  type        = list(string)
  default     = ["10.0.1.0/24", "10.0.2.0/24"]

  validation {
    condition     = length(var.public_subnet_cidrs) == 2 && alltrue([for c in var.public_subnet_cidrs : can(cidrhost(c, 0))])
    error_message = "public_subnet_cidrs must contain exactly 2 valid IPv4 CIDR blocks."
  }
}

variable "private_app_subnet_cidrs" {
  description = "CIDR blocks for the 2 private application subnets (EC2 / Auto Scaling)."
  type        = list(string)
  default     = ["10.0.10.0/24", "10.0.11.0/24"]

  validation {
    condition     = length(var.private_app_subnet_cidrs) == 2 && alltrue([for c in var.private_app_subnet_cidrs : can(cidrhost(c, 0))])
    error_message = "private_app_subnet_cidrs must contain exactly 2 valid IPv4 CIDR blocks."
  }
}

variable "private_db_subnet_cidrs" {
  description = "CIDR blocks for the 2 isolated private database subnets (RDS)."
  type        = list(string)
  default     = ["10.0.20.0/24", "10.0.21.0/24"]

  validation {
    condition     = length(var.private_db_subnet_cidrs) == 2 && alltrue([for c in var.private_db_subnet_cidrs : can(cidrhost(c, 0))])
    error_message = "private_db_subnet_cidrs must contain exactly 2 valid IPv4 CIDR blocks."
  }
}

variable "app_port" {
  description = "TCP port the application tier listens on."
  type        = number
  default     = 8080

  validation {
    condition     = var.app_port >= 1 && var.app_port <= 65535
    error_message = "app_port must be between 1 and 65535."
  }
}

variable "db_port" {
  description = "TCP port the PostgreSQL database listens on."
  type        = number
  default     = 5432

  validation {
    condition     = var.db_port >= 1 && var.db_port <= 65535
    error_message = "db_port must be between 1 and 65535."
  }
}

variable "tags" {
  description = "Additional tags to apply to all resources."
  type        = map(string)
  default     = {}
}
