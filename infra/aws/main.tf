provider "aws" {
  region = var.aws_region

  default_tags {
    tags = local.tags
  }
}

data "aws_availability_zones" "available" {
  state = "available"
}

locals {
  name               = "${var.project}-${var.environment}"
  availability_zones = slice(data.aws_availability_zones.available.names, 0, 2)
  tags = {
    Project     = var.project
    Environment = var.environment
    ManagedBy   = "terraform"
  }
}

module "network" {
  source = "./modules/network"

  name               = local.name
  vpc_cidr           = var.vpc_cidr
  availability_zones = local.availability_zones
  tags               = local.tags
}

resource "aws_security_group" "alb" {
  name        = "${local.name}-alb"
  description = "Public HTTP and HTTPS ingress for the fleet monitoring portal"
  vpc_id      = module.network.vpc_id

  ingress {
    description      = "HTTP"
    from_port        = 80
    to_port          = 80
    protocol         = "tcp"
    cidr_blocks      = ["0.0.0.0/0"]
    ipv6_cidr_blocks = ["::/0"]
  }

  ingress {
    description      = "HTTPS"
    from_port        = 443
    to_port          = 443
    protocol         = "tcp"
    cidr_blocks      = ["0.0.0.0/0"]
    ipv6_cidr_blocks = ["::/0"]
  }

  egress {
    from_port   = 0
    to_port     = 0
    protocol    = "-1"
    cidr_blocks = ["0.0.0.0/0"]
  }

  tags = merge(local.tags, { Name = "${local.name}-alb" })
}

resource "aws_security_group" "ecs" {
  name        = "${local.name}-ecs"
  description = "Only the ALB can reach ECS application ports"
  vpc_id      = module.network.vpc_id

  ingress {
    description     = "Backend from ALB"
    from_port       = 8080
    to_port         = 8080
    protocol        = "tcp"
    security_groups = [aws_security_group.alb.id]
  }

  ingress {
    description     = "Frontend from ALB"
    from_port       = 3000
    to_port         = 3000
    protocol        = "tcp"
    security_groups = [aws_security_group.alb.id]
  }

  egress {
    from_port   = 0
    to_port     = 0
    protocol    = "-1"
    cidr_blocks = ["0.0.0.0/0"]
  }

  tags = merge(local.tags, { Name = "${local.name}-ecs" })
}

resource "aws_lb" "portal" {
  name               = substr("${local.name}-alb", 0, 32)
  internal           = false
  load_balancer_type = "application"
  security_groups    = [aws_security_group.alb.id]
  subnets            = module.network.public_subnet_ids

  enable_deletion_protection = var.enable_deletion_protection
  drop_invalid_header_fields = true

  tags = local.tags
}

resource "aws_lb_target_group" "backend" {
  name        = substr("${local.name}-api", 0, 32)
  port        = 8080
  protocol    = "HTTP"
  target_type = "ip"
  vpc_id      = module.network.vpc_id

  health_check {
    enabled             = true
    path                = "/health/ready"
    matcher             = "200"
    interval            = 30
    timeout             = 5
    healthy_threshold   = 2
    unhealthy_threshold = 3
  }

  deregistration_delay = 30
  tags                 = local.tags
}

resource "aws_lb_target_group" "frontend" {
  name        = substr("${local.name}-web", 0, 32)
  port        = 3000
  protocol    = "HTTP"
  target_type = "ip"
  vpc_id      = module.network.vpc_id

  health_check {
    enabled             = true
    path                = "/"
    matcher             = "200-399"
    interval            = 30
    timeout             = 5
    healthy_threshold   = 2
    unhealthy_threshold = 3
  }

  deregistration_delay = 30
  tags                 = local.tags
}

resource "aws_lb_listener" "http" {
  load_balancer_arn = aws_lb.portal.arn
  port              = 80
  protocol          = "HTTP"

  default_action {
    type = "redirect"

    redirect {
      port        = "443"
      protocol    = "HTTPS"
      status_code = "HTTP_301"
    }
  }
}

resource "aws_lb_listener" "https" {
  load_balancer_arn = aws_lb.portal.arn
  port              = 443
  protocol          = "HTTPS"
  ssl_policy        = "ELBSecurityPolicy-TLS13-1-2-2021-06"
  certificate_arn   = var.acm_certificate_arn

  default_action {
    type             = "forward"
    target_group_arn = aws_lb_target_group.frontend.arn
  }
}

resource "aws_lb_listener_rule" "backend" {
  listener_arn = aws_lb_listener.https.arn
  priority     = 10

  action {
    type             = "forward"
    target_group_arn = aws_lb_target_group.backend.arn
  }

  condition {
    path_pattern {
      values = ["/api/*", "/health/*"]
    }
  }
}

resource "aws_ecs_cluster" "main" {
  name = local.name

  setting {
    name  = "containerInsights"
    value = "enabled"
  }

  tags = local.tags
}

resource "aws_iam_role" "ecs_execution" {
  name = "${local.name}-ecs-execution"

  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Effect = "Allow"
      Principal = {
        Service = "ecs-tasks.amazonaws.com"
      }
      Action = "sts:AssumeRole"
    }]
  })

  tags = local.tags
}

resource "aws_iam_role_policy_attachment" "ecs_execution" {
  role       = aws_iam_role.ecs_execution.name
  policy_arn = "arn:aws:iam::aws:policy/service-role/AmazonECSTaskExecutionRolePolicy"
}

resource "aws_iam_role_policy" "ecs_secrets" {
  name = "${local.name}-secrets"
  role = aws_iam_role.ecs_execution.id

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Effect = "Allow"
      Action = ["secretsmanager:GetSecretValue"]
      Resource = [
        aws_secretsmanager_secret.timescaledb.arn,
        aws_secretsmanager_secret.llm.arn
      ]
    }]
  })
}

resource "aws_iam_role" "ecs_task" {
  name = "${local.name}-ecs-task"

  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Effect = "Allow"
      Principal = {
        Service = "ecs-tasks.amazonaws.com"
      }
      Action = "sts:AssumeRole"
    }]
  })

  tags = local.tags
}

resource "aws_secretsmanager_secret" "timescaledb" {
  name                    = "${local.name}/timescaledb"
  description             = "JSON keys: host, port, database, username, password, sslmode"
  recovery_window_in_days = var.secret_recovery_window_days
  tags                    = local.tags
}

resource "aws_secretsmanager_secret" "llm" {
  name                    = "${local.name}/agent-llm"
  description             = "Optional JSON keys: api_key, model, base_url"
  recovery_window_in_days = var.secret_recovery_window_days
  tags                    = local.tags
}

module "msk" {
  source = "./modules/msk"

  name                   = local.name
  vpc_id                 = module.network.vpc_id
  private_subnet_ids     = module.network.private_subnet_ids
  application_sg_id      = aws_security_group.ecs.id
  kafka_version          = var.kafka_version
  broker_instance_type   = var.kafka_broker_instance_type
  broker_volume_size_gib = var.kafka_broker_volume_size_gib
  tags                   = local.tags
}

module "backend" {
  source = "./modules/ecs-service"

  name               = "${local.name}-backend"
  cluster_id         = aws_ecs_cluster.main.id
  cluster_name       = aws_ecs_cluster.main.name
  execution_role_arn = aws_iam_role.ecs_execution.arn
  task_role_arn      = aws_iam_role.ecs_task.arn
  image_uri          = var.backend_image_uri
  container_port     = 8080
  cpu                = var.backend_cpu
  memory             = var.backend_memory
  desired_count      = var.enable_application_services ? var.backend_desired_count : 0
  min_capacity       = var.enable_application_services ? var.backend_min_capacity : 0
  max_capacity       = var.backend_max_capacity
  private_subnet_ids = module.network.private_subnet_ids
  security_group_ids = [aws_security_group.ecs.id]
  target_group_arn   = aws_lb_target_group.backend.arn
  aws_region         = var.aws_region
  log_retention_days = var.log_retention_days

  environment = {
    APP_ENV                         = var.environment
    HTTP_ADDR                       = ":8080"
    KAFKA_BROKERS                   = module.msk.bootstrap_brokers
    KAFKA_TELEMETRY_TOPIC           = "vehicle.telemetry.v1"
    KAFKA_TELEMETRY_DLQ_TOPIC       = "vehicle.telemetry.dlq.v1"
    KAFKA_TELEMETRY_ANALYTICS_TOPIC = "vehicle.telemetry.analytics.v1"
    KAFKA_CONSUMER_GROUP            = "telemetry-api-${var.environment}"
  }

  secrets = {
    POSTGRES_HOST     = "${aws_secretsmanager_secret.timescaledb.arn}:host::"
    POSTGRES_PORT     = "${aws_secretsmanager_secret.timescaledb.arn}:port::"
    POSTGRES_DB       = "${aws_secretsmanager_secret.timescaledb.arn}:database::"
    POSTGRES_USER     = "${aws_secretsmanager_secret.timescaledb.arn}:username::"
    POSTGRES_PASSWORD = "${aws_secretsmanager_secret.timescaledb.arn}:password::"
    POSTGRES_SSLMODE  = "${aws_secretsmanager_secret.timescaledb.arn}:sslmode::"
  }

  depends_on = [
    aws_iam_role_policy_attachment.ecs_execution,
    aws_iam_role_policy.ecs_secrets,
    aws_lb_listener_rule.backend
  ]
}

module "frontend" {
  source = "./modules/ecs-service"

  name               = "${local.name}-frontend"
  cluster_id         = aws_ecs_cluster.main.id
  cluster_name       = aws_ecs_cluster.main.name
  execution_role_arn = aws_iam_role.ecs_execution.arn
  task_role_arn      = aws_iam_role.ecs_task.arn
  image_uri          = var.frontend_image_uri
  container_port     = 3000
  cpu                = var.frontend_cpu
  memory             = var.frontend_memory
  desired_count      = var.enable_application_services ? var.frontend_desired_count : 0
  min_capacity       = var.enable_application_services ? var.frontend_min_capacity : 0
  max_capacity       = var.frontend_max_capacity
  private_subnet_ids = module.network.private_subnet_ids
  security_group_ids = [aws_security_group.ecs.id]
  target_group_arn   = aws_lb_target_group.frontend.arn
  aws_region         = var.aws_region
  log_retention_days = var.log_retention_days

  environment = {
    NODE_ENV = "production"
    PORT     = "3000"
  }

  depends_on = [aws_lb_listener.https]
}
