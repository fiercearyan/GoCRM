# GoCRM — Architecture

This document explains the system design and the cross-cutting concerns shared by every service. It satisfies the Constitution's requirement that **design precede code**.

## 1. Design goals

- **Independently deployable services** — each service is its own module, container, and database. No shared mutable runtime state.
- **Clean / Hexagonal architecture** — business logic (domain + use cases) sits at the center and depends on nothing; infrastructure (DB, Kafka, Redis, HTTP) depends inward via interfaces (ports).
- **Event-driven** — state changes are published to Kafka so Notification and Audit services react without being on the request path.
- **Multi-tenant** — every domain row is scoped by `organization_id`; every authenticated request carries a tenant claim; queries are always tenant-filtered.
- **Secure by default** — JWT access tokens + rotating refresh tokens, RBAC, rate limiting, input validation, parameterized SQL.

## 2. Layering (Hexagonal / Clean)

The Constitution mandates these layers with dependencies flowing **inward only**:

```
        ┌──────────────────────────────────────────────┐
        │              Driving adapters                 │
        │   HTTP Handler (Gin)   gRPC Handler   Kafka    │
        └───────────────┬──────────────────────────────┘
                        │ depends on
                        ▼
        ┌──────────────────────────────────────────────┐
        │                 Application                   │
        │     Service (use cases) — orchestrates        │
        │     defines PORTS (interfaces) it needs       │
        └───────────────┬──────────────────────────────┘
                        │ depends on
                        ▼
        ┌──────────────────────────────────────────────┐
        │                   Domain                      │
        │   Entities, value objects, domain errors,     │
        │   business invariants. ZERO external imports. │
        └──────────────────────────────────────────────┘
                        ▲ implemented by
        ┌───────────────┴──────────────────────────────┐
        │              Driven adapters                  │
        │  Postgres repo, Redis cache, Kafka producer   │
        │  (satisfy the ports the Service declared)     │
        └──────────────────────────────────────────────┘
```

Concretely, per service:

| Layer        | Package                         | Responsibility                                             | May import                |
|--------------|---------------------------------|------------------------------------------------------------|---------------------------|
| Domain       | `internal/domain`               | Entities, invariants, domain errors                        | stdlib only               |
| Application  | `internal/service`              | Use cases; declares repository/producer/cache **ports**    | `domain`                  |
| DTO          | `internal/dto`                  | Request/response shapes + validation tags                  | stdlib, validator         |
| Driving HTTP | `internal/handler`              | Gin handlers; map DTO ↔ domain; call services              | `service`, `dto`, `pkg`   |
| Driving gRPC | `internal/grpc`                 | gRPC servers implementing proto services                   | `service`, generated pb   |
| Driven DB    | `internal/repository`           | Postgres implementation of ports                           | `domain`, `pkg`           |
| Driven MQ    | `internal/events`               | Kafka producer/consumer implementations of ports           | `domain`, `pkg/kafka`     |
| Config       | `internal/config`               | Env → typed config                                         | `pkg/config`              |
| Wiring       | `cmd/server`                    | Dependency Injection (manual constructor wiring)           | everything                |

**Rules enforced by review:** repository never imports handler; handler never touches `*sql.DB`; domain imports nothing external; ports are defined by the **consumer** (the service), not the implementer.

## 3. Dependency Injection

No DI framework — explicit constructor injection wired in `cmd/server/main.go`. Each component receives its dependencies as interfaces, making everything unit-testable with fakes/mocks. No global mutable state; no `init()` side effects beyond registering Prometheus collectors.

## 4. Cross-cutting concerns (shared `pkg` module)

| Concern        | Package          | Notes                                                                 |
|----------------|------------------|-----------------------------------------------------------------------|
| Config         | `pkg/config`     | Loads typed config from env; fails fast on missing required values    |
| Logging        | `pkg/logger`     | `slog` JSON; injects `trace_id`, `request_id`, `service`, `user_id`   |
| HTTP envelope  | `pkg/httpx`      | Standard success/error envelope + canonical error codes               |
| Errors         | `pkg/apperror`   | Typed app errors mapped to HTTP status + envelope code                |
| JWT            | `pkg/jwt`        | Sign/verify access + refresh; tenant + role claims                    |
| Middleware     | `pkg/middleware` | request-id, recovery, CORS, structured logging, authn, RBAC, ratelimit |
| Redis          | `pkg/redis`      | Thin abstraction; every setter requires a TTL                         |
| Kafka          | `pkg/kafka`      | Producer/consumer + standard `Event` envelope + outbox helper         |
| Tracing/metrics| `pkg/otel`       | OpenTelemetry tracer + Prometheus registry                            |
| Health         | `pkg/health`     | `/health`, `/ready`, `/metrics` handlers + dependency probes          |
| Pagination     | `pkg/pagination` | Parse/validate page, size, sort, filter from query params            |

## 5. Request lifecycle (HTTP)

```
client → Gin engine
  → recovery middleware (no panic escapes; logs + 500 envelope)
  → request-id middleware (generates/propagates X-Request-ID)
  → OTel middleware (starts span, injects trace_id)
  → logging middleware (structured access log)
  → CORS middleware
  → rate-limit middleware (Redis token bucket, per-IP and per-user)
  → auth middleware (validates JWT, loads claims into context)   [protected routes]
  → RBAC middleware (checks required permission for the route)   [protected routes]
  → handler → service → repository/cache/producer
  → httpx envelope writer
```

Context (`context.Context`) is threaded from the handler down to the DB driver, carrying the trace, request id, tenant id, and user id, and enabling cancellation/timeouts everywhere.

## 6. Data ownership

Database-per-service. No service reads another service's tables directly. Cross-service reads happen via gRPC (synchronous, e.g. "is this token valid / what are this user's roles") or via Kafka projections (asynchronous, e.g. Audit service builds its own log from events). This keeps services independently deployable and avoids a shared schema becoming a distributed monolith.

## 7. Resilience & operations

- **Graceful shutdown** — SIGINT/SIGTERM trigger draining of the HTTP and gRPC servers and the Kafka consumer with a bounded timeout.
- **Health/readiness** — `/health` is liveness (process up); `/ready` checks DB + Redis + Kafka reachability; Kubernetes uses both.
- **Timeouts & retries** — every outbound call uses a context deadline; Kafka producer uses bounded retries; consumers are idempotent (dedupe on `event_id`).
- **Observability** — Prometheus metrics (RED: rate, errors, duration), OTel traces exported via OTLP, structured logs correlated by `trace_id`.

## 8. Why these choices (ADR summaries)

- **gRPC for sync auth, Kafka for async events.** Auth introspection is request-blocking and needs typed contracts + low latency → gRPC. Notifications/audit must not block the user request and must tolerate consumer downtime → Kafka.
- **Database-per-service over shared DB.** Enables independent deploys/migrations and clear ownership; the cost (no cross-service joins) is paid with events + gRPC, which is the intended trade-off.
- **Manual DI over a framework.** Explicit wiring is the most readable and testable for a service of this size and avoids reflection-based magic.
- **`slog` over a third-party logger.** Standard library, structured, zero-dependency, supports handlers for trace correlation.

See per-service docs for feature-level design, sequence diagrams, and API/DB contracts.
