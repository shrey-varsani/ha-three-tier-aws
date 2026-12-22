terraform {
  required_version = ">= 1.5"

  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 5.0"
    }
  }
}

data "aws_ami" "al2023" {
  count = var.ami_id == null ? 1 : 0

  most_recent = true
  owners      = ["amazon"]

  filter {
    name   = "name"
    values = ["al2023-ami-2023.*-x86_64"]
  }

  filter {
    name   = "virtualization-type"
    values = ["hvm"]
  }
}

locals {
  name_prefix = "${var.project_name}-${var.environment}"
  ami_id      = var.ami_id != null ? var.ami_id : data.aws_ami.al2023[0].id

  common_tags = merge(
    {
      Project     = var.project_name
      Environment = var.environment
      ManagedBy   = "terraform"
    },
    var.tags,
  )

  # Environment variables matching internal/config/config.go
  app_env = merge(
    {
      APP_ENV      = var.environment
      SERVER_PORT  = tostring(var.app_port)
      DB_HOST      = var.db_address
      DB_PORT      = tostring(var.db_port)
      DB_NAME      = var.db_name
      DB_USER      = var.db_username
      DB_SSLMODE   = var.db_sslmode
      AUTO_MIGRATE = "true"
    },
    var.db_password != null ? { DB_PASSWORD = var.db_password } : {},
    var.db_master_user_secret_arn != null ? { DB_SECRET_ARN = var.db_master_user_secret_arn } : {},
    var.s3_bucket_id != null ? { S3_BUCKET = var.s3_bucket_id } : {},
    var.extra_env,
  )

  app_env_lines = join("\n", [for k in sort(keys(local.app_env)) : "${k}=${local.app_env[k]}"])

  docker_bootstrap_script = <<-DOCKER
    dnf install -y docker
    systemctl enable --now docker
    docker pull ${coalesce(var.app_image, "unused")}
    docker rm -f ha-three-tier-api || true
    docker run -d --name ha-three-tier-api --restart unless-stopped \
      --env-file /etc/app/app.env \
      -p ${var.app_port}:${var.app_port} \
      ${coalesce(var.app_image, "unused")}
  DOCKER

  docker_bootstrap = var.app_image != null ? local.docker_bootstrap_script : ""

  user_data = <<-EOF
    #!/bin/bash
    set -euo pipefail

    mkdir -p /etc/app
    cat <<'ENVEOF' > /etc/app/app.env
    ${local.app_env_lines}
    ENVEOF

    # Populate INSTANCE_ID from IMDSv2 (fallback to hostname)
    TOKEN="$(curl -fsS -X PUT "http://169.254.169.254/latest/api/token" -H "X-aws-ec2-metadata-token-ttl-seconds: 60" || true)"
    if [ -n "$TOKEN" ]; then
      INSTANCE_ID="$(curl -fsS -H "X-aws-ec2-metadata-token: $TOKEN" "http://169.254.169.254/latest/meta-data/instance-id" || hostname)"
    else
      INSTANCE_ID="$(hostname)"
    fi
    echo "INSTANCE_ID=$${INSTANCE_ID}" >> /etc/app/app.env

    chmod 600 /etc/app/app.env
    ${local.docker_bootstrap}
  EOF
}

# ------------------------------------------------------------------------------
# Application Load Balancer (public subnets, alb_sg)
# ------------------------------------------------------------------------------

#trivy:ignore:AWS-0053 Internet-facing ALB is intentional as the public ingress tier of the three-tier architecture.
resource "aws_lb" "app" {
  name                       = substr("${local.name_prefix}-alb", 0, 32)
  internal                   = false
  load_balancer_type         = "application"
  security_groups            = [var.alb_sg_id]
  subnets                    = var.public_subnet_ids
  drop_invalid_header_fields = true

  tags = merge(local.common_tags, {
    Name = "${local.name_prefix}-alb"
    Tier = "public"
  })
}

# ------------------------------------------------------------------------------
# Target Group (port 8080, health check /health/ready)
# ------------------------------------------------------------------------------

resource "aws_lb_target_group" "app" {
  name                 = substr("${local.name_prefix}-app-tg", 0, 32)
  port                 = var.app_port
  protocol             = "HTTP"
  vpc_id               = var.vpc_id
  target_type          = "instance"
  deregistration_delay = 30

  health_check {
    enabled             = true
    path                = var.health_check_path
    port                = "traffic-port"
    protocol            = "HTTP"
    matcher             = "200"
    interval            = 15
    timeout             = 5
    healthy_threshold   = 2
    unhealthy_threshold = 3
  }

  lifecycle {
    create_before_destroy = true
  }

  tags = merge(local.common_tags, {
    Name = "${local.name_prefix}-app-tg"
    Tier = "private-app"
  })
}

#trivy:ignore:AWS-0054 Falls back to HTTP forwarding when certificate_arn is not provided; set certificate_arn to redirect HTTP->HTTPS and terminate TLS 1.3.
resource "aws_lb_listener" "http" {
  load_balancer_arn = aws_lb.app.arn
  port              = 80
  protocol          = "HTTP"

  default_action {
    type             = var.certificate_arn != null ? "redirect" : "forward"
    target_group_arn = var.certificate_arn == null ? aws_lb_target_group.app.arn : null

    dynamic "redirect" {
      for_each = var.certificate_arn != null ? [1] : []
      content {
        port        = "443"
        protocol    = "HTTPS"
        status_code = "HTTP_301"
      }
    }
  }

  tags = merge(local.common_tags, {
    Name = "${local.name_prefix}-alb-http-listener"
  })
}

resource "aws_lb_listener" "https" {
  count = var.certificate_arn != null ? 1 : 0

  load_balancer_arn = aws_lb.app.arn
  port              = 443
  protocol          = "HTTPS"
  ssl_policy        = "ELBSecurityPolicy-TLS13-1-2-2021-06"
  certificate_arn   = var.certificate_arn

  default_action {
    type             = "forward"
    target_group_arn = aws_lb_target_group.app.arn
  }

  tags = merge(local.common_tags, {
    Name = "${local.name_prefix}-alb-https-listener"
  })
}

# ------------------------------------------------------------------------------
# Launch Template & Auto Scaling Group (private app subnets, app_sg, IAM profile)
# ------------------------------------------------------------------------------

resource "aws_launch_template" "app" {
  name_prefix            = "${local.name_prefix}-app-"
  image_id               = local.ami_id
  instance_type          = var.instance_type
  key_name               = var.key_name
  update_default_version = true

  iam_instance_profile {
    name = var.iam_instance_profile_name
  }

  vpc_security_group_ids = [var.app_sg_id]

  metadata_options {
    http_endpoint = "enabled"
    http_tokens   = "required"
  }

  block_device_mappings {
    device_name = "/dev/xvda"

    ebs {
      volume_size = 20
      volume_type = "gp3"
      encrypted   = true
    }
  }

  user_data = base64encode(local.user_data)

  tag_specifications {
    resource_type = "instance"
    tags = merge(local.common_tags, {
      Name = "${local.name_prefix}-app"
      Tier = "private-app"
    })
  }

  tag_specifications {
    resource_type = "volume"
    tags = merge(local.common_tags, {
      Name = "${local.name_prefix}-app-volume"
      Tier = "private-app"
    })
  }

  tags = merge(local.common_tags, {
    Name = "${local.name_prefix}-app-lt"
    Tier = "private-app"
  })
}

resource "aws_autoscaling_group" "app" {
  name                      = "${local.name_prefix}-app-asg"
  vpc_zone_identifier       = var.private_app_subnet_ids
  min_size                  = var.asg_min_size
  desired_capacity          = var.asg_desired_capacity
  max_size                  = var.asg_max_size
  target_group_arns         = [aws_lb_target_group.app.arn]
  health_check_type         = "ELB"
  health_check_grace_period = 120

  launch_template {
    id      = aws_launch_template.app.id
    version = "$Latest"
  }

  instance_refresh {
    strategy = "Rolling"
    preferences {
      min_healthy_percentage = 50
    }
  }

  dynamic "tag" {
    for_each = merge(local.common_tags, {
      Name = "${local.name_prefix}-app"
      Tier = "private-app"
    })

    content {
      key                 = tag.key
      value               = tag.value
      propagate_at_launch = true
    }
  }
}
