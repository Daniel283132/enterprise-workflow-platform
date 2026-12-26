# Roadmap

## Phase 1 — implemented MVP
- [x] Go API health check
- [x] Create and list tenant-scoped tasks
- [x] PostgreSQL schema and persistence
- [x] React task dashboard
- [x] Docker Compose environment
- [x] Python Kafka consumer example
- [x] Basic Go unit test

## Phase 2 — security and reliability
- [ ] Authentication and JWT verification
- [ ] Organization membership and RBAC
- [ ] PostgreSQL RLS with transaction-scoped tenant context
- [ ] FORCE ROW LEVEL SECURITY and least-privilege DB role
- [ ] Transactional outbox and retryable event publisher
- [ ] Idempotent event consumers

## Phase 3 — product functionality
- [ ] Projects and employee management
- [ ] Task assignment, due dates, priorities, and status transitions
- [ ] Pagination, filtering, and search
- [ ] Audit history and activity feed

## Phase 4 — quality and operations
- [ ] API integration tests with disposable PostgreSQL
- [ ] Frontend component and browser E2E tests
- [ ] GitHub Actions CI pipeline
- [ ] Structured logs, metrics, tracing, and health probes

## Phase 5 — cloud
- [ ] Terraform modules
- [ ] AWS ECS Fargate, RDS, ECR, Secrets Manager, CloudWatch
- [ ] Managed Kafka-compatible event streaming if justified
- [ ] Staging and production deployment workflows
