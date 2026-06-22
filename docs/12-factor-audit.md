# Twelve-factor deployment audit

Date: 2026-06-22

| Factor | Status | Evidence and action |
| --- | --- | --- |
| I. Codebase | ✅ | Backend, frontend, mobile and infrastructure share one Git repository with environment-specific Terraform variables. |
| II. Dependencies | ✅ | Go modules, npm lockfiles, Bundler and Terraform provider lockfiles declare reproducible dependencies. Container images must include all runtime binaries. |
| III. Config | ✅ | ECS injects environment variables and Secrets Manager references; credentials are not committed. |
| IV. Backing services | ✅ | TimescaleDB and Kafka are addressed through configuration and can be replaced without domain changes. |
| V. Build, release, run | ✅ | Immutable image URIs are release inputs. `enable_application_services` separates infrastructure/secret preparation from process activation. |
| VI. Processes | ✅ | ECS Fargate tasks are stateless; durable telemetry, queues and analytics live in backing services. |
| VII. Port binding | ✅ | Backend binds `HTTP_ADDR=:8080`; frontend receives `PORT=3000`; ALB routes to those ports. |
| VIII. Concurrency | ✅ | Independent ECS services use target-tracking autoscaling and backend replicas share a Kafka consumer group. |
| IX. Disposability | ✅ | Backend handles SIGTERM and performs bounded HTTP shutdown. ALB deregistration delay is 30 seconds. |
| X. Dev/prod parity | ⚠️ | Local Compose uses Kafka plaintext and TimescaleDB containers, matching protocols but not managed-service operations. Add container build definitions and CI image publishing. |
| XI. Logs | ✅ | Go logs to stdout; ECS and MSK stream logs to CloudWatch with retention. |
| XII. Admin processes | ⚠️ | Migrations are isolated locally, but AWS still needs a dedicated migration image/task definition before real deployment. |

## Accepted security transition

MSK plaintext is private and restricted to the ECS security group because the
current Kafka adapter has no TLS/IAM authentication. Add TLS/SASL support before
using this model for a hardened production deployment.
