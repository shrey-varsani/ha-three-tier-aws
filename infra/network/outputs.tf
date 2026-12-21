output "vpc_id" {
  description = "ID of the VPC."
  value       = aws_vpc.this.id
}

output "vpc_cidr_block" {
  description = "CIDR block of the VPC."
  value       = aws_vpc.this.cidr_block
}

output "availability_zones" {
  description = "Availability Zones used by the subnets."
  value       = local.azs
}

output "public_subnet_ids" {
  description = "IDs of the 2 public subnets (ALB and NAT Gateway)."
  value       = aws_subnet.public[*].id
}

output "private_app_subnet_ids" {
  description = "IDs of the 2 private application subnets (EC2 / Auto Scaling)."
  value       = aws_subnet.private_app[*].id
}

output "private_db_subnet_ids" {
  description = "IDs of the 2 isolated private database subnets (RDS)."
  value       = aws_subnet.private_db[*].id
}

output "internet_gateway_id" {
  description = "ID of the Internet Gateway."
  value       = aws_internet_gateway.this.id
}

output "nat_gateway_id" {
  description = "ID of the single NAT Gateway."
  value       = aws_nat_gateway.this.id
}

output "nat_eip_public_ip" {
  description = "Public Elastic IP assigned to the NAT Gateway."
  value       = aws_eip.nat.public_ip
}

output "public_route_table_id" {
  description = "ID of the public route table."
  value       = aws_route_table.public.id
}

output "private_app_route_table_id" {
  description = "ID of the private application route table."
  value       = aws_route_table.private_app.id
}

output "private_db_route_table_id" {
  description = "ID of the isolated database route table."
  value       = aws_route_table.private_db.id
}

output "alb_sg_id" {
  description = "ID of the ALB security group."
  value       = aws_security_group.alb.id
}

output "app_sg_id" {
  description = "ID of the application tier security group."
  value       = aws_security_group.app.id
}

output "db_sg_id" {
  description = "ID of the database tier security group."
  value       = aws_security_group.db.id
}
