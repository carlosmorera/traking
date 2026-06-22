variable "project" {
  type        = string
  description = "Project prefix used for resource names and tags."
  default     = "fleet-monitoring"
}

variable "environment" {
  type        = string
  description = "Deployment environment such as dev, staging or prod."
  default     = "dev"
}

variable "aws_region" {
  type        = string
  description = "AWS region for the deployment."
  default     = "us-east-1"
}

variable "vpc_cidr" {
  type        = string
  description = "CIDR assigned to the application VPC."
  default     = "10.42.0.0/16"
}

variable "acm_certificate_arn" {
  type        = string
  description = "ACM certificate ARN for the public HTTPS listener."
}

variable "backend_image_uri" {
  type        = string
  description = "Immutable backend container image URI, preferably pinned by digest."
}

variable "frontend_image_uri" {
  type        = string
  description = "Immutable frontend image URI built with NEXT_PUBLIC_TELEMETRY_API_URL pointing to the ALB."
}

variable "backend_cpu" {
  type    = number
  default = 512
}

variable "backend_memory" {
  type    = number
  default = 1024
}

variable "backend_desired_count" {
  type    = number
  default = 2
}

variable "backend_min_capacity" {
  type    = number
  default = 2
}

variable "backend_max_capacity" {
  type    = number
  default = 8
}

variable "frontend_cpu" {
  type    = number
  default = 256
}

variable "frontend_memory" {
  type    = number
  default = 512
}

variable "frontend_desired_count" {
  type    = number
  default = 2
}

variable "frontend_min_capacity" {
  type    = number
  default = 2
}

variable "frontend_max_capacity" {
  type    = number
  default = 6
}

variable "kafka_version" {
  type        = string
  description = "MSK Kafka version compatible with the application client."
  default     = "3.6.0"
}

variable "kafka_broker_instance_type" {
  type    = string
  default = "kafka.m7g.large"
}

variable "kafka_broker_volume_size_gib" {
  type    = number
  default = 100
}

variable "log_retention_days" {
  type    = number
  default = 30
}

variable "secret_recovery_window_days" {
  type    = number
  default = 7
}

variable "enable_deletion_protection" {
  type        = bool
  description = "Protects the ALB from accidental deletion in persistent environments."
  default     = false
}

variable "enable_application_services" {
  type        = bool
  description = "Starts ECS tasks only after images and secret values are ready."
  default     = false
}
