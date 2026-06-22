output "alb_dns_name" {
  description = "Public DNS name of the application load balancer."
  value       = aws_lb.portal.dns_name
}

output "backend_service_name" {
  value = module.backend.service_name
}

output "frontend_service_name" {
  value = module.frontend.service_name
}

output "msk_bootstrap_brokers" {
  description = "Private plaintext bootstrap brokers consumed by ECS."
  value       = module.msk.bootstrap_brokers
}

output "private_subnet_ids" {
  value = module.network.private_subnet_ids
}

output "timescaledb_secret_arn" {
  description = "Populate this secret out-of-band before starting the backend service."
  value       = aws_secretsmanager_secret.timescaledb.arn
}
