provider "aws" {
  region = var.aws_region
}

locals {
  name = "${var.project}-${var.environment}"
  tags = {
    Project     = var.project
    Environment = var.environment
    ManagedBy   = "terraform"
  }
}

resource "aws_vpc" "main" {
  cidr_block           = "10.42.0.0/16"
  enable_dns_hostnames = true
  enable_dns_support   = true
  tags                 = merge(local.tags, { Name = local.name })
}

resource "aws_cloudwatch_log_group" "telemetry" {
  name              = "/${local.name}/telemetry"
  retention_in_days = 14
  tags              = local.tags
}

output "vpc_id" {
  value = aws_vpc.main.id
}
