locals {
  common_tags = merge(
    {
      Project     = var.project_name
      Environment = var.environment
      ManagedBy   = "terraform"
    },
    var.tags,
  )
}

module "network" {
  source = "./network"

  project_name             = var.project_name
  environment              = var.environment
  vpc_cidr                 = var.vpc_cidr
  azs                      = var.azs
  public_subnet_cidrs      = var.public_subnet_cidrs
  private_app_subnet_cidrs = var.private_app_subnet_cidrs
  private_db_subnet_cidrs  = var.private_db_subnet_cidrs
  app_port                 = var.app_port
  db_port                  = var.db_port
  tags                     = var.tags
}

module "data" {
  source = "./data"

  project_name           = var.project_name
  environment            = var.environment
  private_db_subnet_ids  = module.network.private_db_subnet_ids
  db_sg_id               = module.network.db_sg_id
  db_name                = var.db_name
  db_username            = var.db_username
  db_password            = var.db_password
  db_engine_version      = var.db_engine_version
  db_instance_class      = var.db_instance_class
  db_port                = var.db_port
  multi_az               = var.multi_az
  db_deletion_protection = var.db_deletion_protection
  skip_final_snapshot    = var.skip_final_snapshot
  s3_bucket_name         = var.s3_bucket_name
  s3_force_destroy       = var.s3_force_destroy
  tags                   = var.tags
}

module "compute" {
  source = "./compute"

  project_name              = var.project_name
  environment               = var.environment
  vpc_id                    = module.network.vpc_id
  public_subnet_ids         = module.network.public_subnet_ids
  private_app_subnet_ids    = module.network.private_app_subnet_ids
  alb_sg_id                 = module.network.alb_sg_id
  app_sg_id                 = module.network.app_sg_id
  iam_instance_profile_name = module.data.iam_instance_profile_name
  db_address                = module.data.db_address
  db_port                   = module.data.db_port
  db_name                   = module.data.db_name
  db_username               = var.db_username
  db_password               = var.db_password
  db_master_user_secret_arn = module.data.db_master_user_secret_arn
  s3_bucket_id              = module.data.s3_bucket_id
  app_port                  = var.app_port
  certificate_arn           = var.certificate_arn
  instance_type             = var.instance_type
  ami_id                    = var.ami_id
  key_name                  = var.key_name
  app_image                 = var.app_image
  asg_min_size              = var.asg_min_size
  asg_desired_capacity      = var.asg_desired_capacity
  asg_max_size              = var.asg_max_size
  extra_env                 = var.extra_env
  tags                      = var.tags
}
