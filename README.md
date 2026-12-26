# Enterprise Workflow Management Platform

A portfolio MVP for managing organizations, projects, and tasks with a Go API, React + TypeScript UI, PostgreSQL, Docker Compose, and a small Python Kafka event consumer.

## Current implementation status

This repository is a **working starter MVP**, not a production-ready enterprise SaaS product.

Implemented:
- Go REST API with health and task endpoints
- PostgreSQL persistence and tenant-scoped task queries
- React + TypeScript task dashboard
- Docker Compose environment with PostgreSQL, Redpanda (Kafka-compatible), API, frontend, and Python worker
- Python Kafka consumer example
- Basic Go unit tests and database initialization

Not yet implemented:
- User login, JWT validation, and production RBAC
- PostgreSQL Row-Level Security policies
- Transactional outbox and reliable event publishing from the API
- Full project/employee CRUD, audit trails, observability, CI/CD, and AWS Terraform deployment

**Security note:** The MVP uses an `X-Tenant-ID` request header for demonstration. It is not safe for production because clients can choose the header. In production, derive tenant identity from a verified authentication token and enforce authorization in the API and database.

## Architecture

- `apps/api`: Go HTTP API; PostgreSQL persistence
- `apps/web`: React + TypeScript dashboard
- `apps/worker`: Python Kafka consumer example
- `infrastructure`: Dockerfiles and Compose configuration
- `docs`: architecture and implementation roadmap

## Run locally with Docker

Prerequisites: Docker Desktop with the WSL 2 backend enabled.

```bash
docker compose up --build
```

Open:
- Frontend: http://localhost:5173
- API health: http://localhost:8080/health
- API tasks: http://localhost:8080/api/v1/tasks (send `X-Tenant-ID: demo`)

Create a task:

```bash
curl -X POST http://localhost:8080/api/v1/tasks \
  -H "Content-Type: application/json" \
  -H "X-Tenant-ID: demo" \
  -d '{"title":"Prepare project demo","description":"Show the MVP to the team"}'
```

Stop:

```bash
docker compose down
```

Remove database data too:

```bash
docker compose down -v
```

## Run API tests locally

```bash
cd apps/api
go test ./...
```

## Suggested next engineering milestones

1. Replace demo tenant header with authentication-derived tenant context.
2. Add PostgreSQL RLS and transaction-scoped tenant context.
3. Add a transactional outbox so database changes and events remain consistent.
4. Add project and employee modules, validation, pagination, and audit history.
5. Add API/UI integration tests and GitHub Actions.
6. Add Terraform for AWS ECS Fargate, RDS, ECR, Secrets Manager, and CloudWatch.

## Interview positioning

Describe this accurately as a personal portfolio MVP that you have implemented and are extending. Do not claim the roadmap items are already implemented.
