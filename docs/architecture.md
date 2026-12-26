# Architecture overview

```text
React + TypeScript browser
          |
          | HTTP / JSON
          v
       Go REST API ---------> PostgreSQL
          |
          | (Kafka demo infrastructure is available)
          v
       Redpanda <---------- Python consumer
```

The API currently persists tenant-scoped tasks in PostgreSQL. Redpanda provides a Kafka-compatible broker and the Python worker demonstrates consuming events. The API does **not yet publish task events**; adding a transactional outbox is a planned milestone.

## Tenant isolation in this MVP

Every task row has a `tenant_id`. The API filters reads and writes by the `X-Tenant-ID` header. This demonstrates the data model and query boundary, but is not secure authentication. A production design must derive tenant identity from a verified user session/JWT, authorize membership and roles, and enforce isolation with PostgreSQL RLS as defense in depth.

## Key design decisions

- Start as a small modular application rather than prematurely splitting into many microservices.
- Use PostgreSQL as the source of truth for task records.
- Use a Kafka-compatible broker for future asynchronous domain events.
- Keep the frontend separate from the API and communicate through HTTP/JSON.
- Containerize components so the local environment is reproducible.
