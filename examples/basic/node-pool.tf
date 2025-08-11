module "node_pool" {
  source = "../.."

  profile = var.aws_profile
  region = var.aws_region

  node_pool_name = "test"

  cpu_limit = "1"
  memory_limit = "4Gi"
}
