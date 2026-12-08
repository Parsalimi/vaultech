# Architecture

CS Vault will use a modular monolith: a React/TypeScript browser client calls a Go REST API, which contains domain services and PostgreSQL persistence. Backend modules are organized by capability (auth, academics, courses, professors, reviews) and HTTP handlers do not own business rules.

The first slice establishes configuration, a health endpoint, and authentication primitives. PostgreSQL-backed account activation and sessions are the next slice; the migration directory is versioned from the start.

## Backend package boundaries

The Go backend is a modular monolith: one binary, explicit dependency wiring, and capability-owned persistence.

```text
cmd/api                  composition root and process lifecycle
internal/config          environment parsing and validation
internal/database        PostgreSQL pool creation and readiness ping
internal/transport       HTTP server, timeouts, signal shutdown
internal/httpapi          JSON envelope, validation, pagination, routing
internal/academic        university domain models, service, repository, handler
```

Repositories own SQL. Services contain capability business rules and are tested without HTTP. Handlers translate HTTP requests/responses and do not construct database connections. New capability packages should follow this shape only when the capability requires it; shared abstractions should not be introduced speculatively.
