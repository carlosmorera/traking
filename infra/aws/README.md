# AWS deployment model

This Terraform stack models a production-shaped deployment without applying it.

## Components

- Two-AZ VPC with public ALB subnets and private ECS/MSK subnets.
- HTTPS ALB listener backed by ACM, with HTTP redirected to HTTPS.
- ECS Fargate services for backend and frontend with target tracking autoscaling.
- Provisioned MSK with private plaintext listeners because the current Go Kafka
  adapter does not implement IAM/SASL authentication.
- Secrets Manager containers for TimescaleDB and the optional LLM planner.
- CloudWatch log groups for application processes and MSK brokers.

## Required release inputs

Copy `terraform.tfvars.example` and provide immutable backend/frontend image
URIs and an ACM certificate. Create a DNS alias for the ALB. The frontend image
must be built with `NEXT_PUBLIC_TELEMETRY_API_URL` pointing to that HTTPS name
because Next.js inlines this value at build time.

Before starting the backend, populate the TimescaleDB secret with:

```json
{
  "host": "managed-timescale.example",
  "port": "5432",
  "database": "fleet_monitoring",
  "username": "fleet",
  "password": "replace",
  "sslmode": "require"
}
```

The first infrastructure release must keep `enable_application_services =
false`. After secret values and immutable images exist, set it to `true` in the
release configuration. This prevents ECS from cycling tasks against an empty
secret.

TimescaleDB remains an external backing service intentionally. The application
migrations require the TimescaleDB extension, hypertables and compression
policies; replacing it with standard RDS PostgreSQL would not be compatible.

## Validation

```bash
terraform -chdir=infra/aws init -backend=false
terraform -chdir=infra/aws fmt -check -recursive
terraform -chdir=infra/aws validate
```

No `terraform apply` is part of this repository's acceptance criteria.

MSK plaintext is restricted by security group to ECS tasks. Migrating the Kafka
adapter to TLS/IAM is required before classifying this model as hardened
production infrastructure.

## Twelve-factor mapping

- Configuration and credentials are injected through environment variables and
  Secrets Manager.
- Kafka and TimescaleDB are replaceable backing services.
- Images are immutable build artifacts; ECS task definitions combine builds
  with release configuration.
- ECS tasks are stateless, disposable processes with ALB health checks.
- CPU target tracking scales process instances horizontally.
- Application and broker logs stream to CloudWatch.
- Migrations remain an explicit one-off process using the same release image.
