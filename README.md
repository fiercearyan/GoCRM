# GoCRM

A production-grade, multi-tenant CRM platform built as a set of Go microservices — inspired by Salesforce, simplified for learning, but engineered to production standards.

> This repository is governed by [`instructions.md`](./instructions.md) (the **Project Constitution**). Every change must comply with it.

## Status

| Component            | State        | Notes                                                              |
|----------------------|--------------|--------------------------------------------------------------------|
| Platform design      | ✅ Done      | See [`docs/`](./docs)                                              |
| Shared `pkg` module  | ✅ Done      | logger, config, jwt, httpx, middleware, redis, kafka, otel, health |
| **Auth Service**     | ✅ Done      | Multi-tenant, RBAC, JWT + refresh, bcrypt, gRPC, Kafka, tests      |
| Lead Service         | ⏳ Planned   | Next increment                                                     |
| Customer Service     | ⏳ Planned   |                                                                    |
| Task Service         | ⏳ Planned   |                                                                    |
| Notification Service | ⏳ Planned   |                                                                    |
| Audit Service        | ⏳ Planned   |                                                                    |
| AI Assistant Service | ⏳ Planned   | Pluggable LLM provider                                             |
| API Gateway          | ⏳ Planned   |                                                                    |

## Architecture at a glance

```
                 ┌──────────────┐
   Clients ────▶ │ API Gateway  │ ──REST──▶ services (REST)
                 └──────┬───────┘
                        │ gRPC (auth introspection / RBAC)
        ┌───────────────┼───────────────────────────────────────────┐
        ▼               ▼               ▼            ▼                ▼
   Auth Svc       Lead Svc        Customer Svc   Task Svc       AI Assistant
        │               │               │            │                │
        └──────── Kafka (events) ────────┴────────────┴────────────────┘
                        │
            ┌───────────┴────────────┐
            ▼                        ▼
      Notification Svc          Audit Svc
```

Each service owns its own PostgreSQL schema/database (database-per-service), uses Redis for caching/sessions/rate-limiting, and communicates asynchronously via Kafka using a standard event envelope. Synchronous cross-service auth checks use gRPC.

Read the design docs in order:

1. [`docs/ARCHITECTURE.md`](./docs/ARCHITECTURE.md) — principles, layering, cross-cutting concerns
2. [`docs/SERVICE_BOUNDARIES.md`](./docs/SERVICE_BOUNDARIES.md) — what each service owns
3. [`docs/ER_DIAGRAM.md`](./docs/ER_DIAGRAM.md) — data model (Mermaid)
4. [`docs/EVENTS.md`](./docs/EVENTS.md) — Kafka topics + event schemas
5. [`docs/AUTH_SERVICE.md`](./docs/AUTH_SERVICE.md) — the first implemented service, end to end

## Repository layout

```
GoCRM/
├── go.work                 # Go workspace tying modules together
├── Makefile                # dev workflow (build/test/lint/proto/migrate)
├── docs/                   # design documentation
├── proto/                  # gRPC contracts (.proto)
├── deploy/
│   ├── docker-compose.yml  # local dev: postgres, redis, kafka, services
│   └── k8s/                # Kubernetes manifests
├── pkg/                    # shared library module (github.com/gocrm/pkg)
│   └── ...
└── services/
    └── auth/               # Auth Service module (github.com/gocrm/services/auth)
        ├── cmd/server/
        ├── internal/
        ├── migrations/
        └── Dockerfile
```

## Local development

Prerequisites: Go 1.24+, Docker, Docker Compose, `protoc` (only if regenerating gRPC stubs), `migrate` CLI (optional).

```bash
# Bring up infra + auth service
make up

# Run auth service tests
make test

# Lint
make lint

# Tear down
make down
```

Configuration is via environment variables only (12-factor) — see [`docs/AUTH_SERVICE.md`](./docs/AUTH_SERVICE.md#configuration) and `deploy/docker-compose.yml`. **No secrets are committed.**

## License

Educational sample. Not affiliated with Salesforce.
