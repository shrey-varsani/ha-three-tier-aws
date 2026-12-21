# ------------------------------------------------------------------------------
# Application Load Balancer Outputs
# ------------------------------------------------------------------------------

output "alb_id" {
  description = "ID of the Application Load Balancer."
  value       = aws_lb.app.id
}

output "alb_arn" {
  description = "ARN of the Application Load Balancer."
  value       = aws_lb.app.arn
}

output "alb_dns_name" {
  description = "DNS name of the Application Load Balancer."
  value       = aws_lb.app.dns_name
}

output "alb_zone_id" {
  description = "Canonical hosted zone ID of the Application Load Balancer (for Route 53 aliases)."
  value       = aws_lb.app.zone_id
}

output "alb_listener_http_arn" {
  description = "ARN of the HTTP (port 80) listener on the ALB."
  value       = aws_lb_listener.http.arn
}

# ------------------------------------------------------------------------------
# Target Group Outputs
# ------------------------------------------------------------------------------

output "target_group_arn" {
  description = "ARN of the application Target Group."
  value       = aws_lb_target_group.app.arn
}

output "target_group_name" {
  description = "Name of the application Target Group."
  value       = aws_lb_target_group.app.name
}

# ------------------------------------------------------------------------------
# Launch Template & Auto Scaling Group Outputs
# ------------------------------------------------------------------------------

output "launch_template_id" {
  description = "ID of the application Launch Template."
  value       = aws_launch_template.app.id
}

output "launch_template_latest_version" {
  description = "Latest version number of the application Launch Template."
  value       = aws_launch_template.app.latest_version
}

output "autoscaling_group_id" {
  description = "ID of the application Auto Scaling Group."
  value       = aws_autoscaling_group.app.id
}

output "autoscaling_group_name" {
  description = "Name of the application Auto Scaling Group."
  value       = aws_autoscaling_group.app.name
}

output "autoscaling_group_arn" {
  description = "ARN of the application Auto Scaling Group."
  value       = aws_autoscaling_group.app.arn
}
