# Verification & Constitution Compliance

## How this increment was verified

The build environment used to generate this code had no Go toolchain and no
outbound network, so `go build`/`go test` could not be run here. Verification
was therefore done by **manual review**: interface-satisfaction checks (every
adapter against the port it implements), import/dependency-direction review, and
SQL-vs-struct column reconciliation. Before running locally, execute:

```bash
make tidy     # resolves go.sum for both modules (needs network)
make test     # unit + API tests, race detector
make lint     # golangci-lint
make proto    # only if you want the gRPC stubs + `-tags grpc` build
make up       # full stack via docker compose
```

`make tidy` is required first because `go.sum` files are intentionally not
committed (dependency versions in `go.mod` are best-effort and `tidy` pins them).

## gRPC build note

The gRPC server depends on protoc-generated code. To keep the repo building out
of the box, the real implementation is behind the `grpc` build tag
(`server_enabled.go`); the default build uses a no-op (`server_disabled.go`).
Enable it with:

```bash
make proto                      # generates services/auth/internal/grpcserver/genpb/...
cd services/auth && go build -tags grpc ./...
```

## Constitution compliance checklist (Auth increment)

| Rule | Where satisfied |
|------|-----------------|
| Production-grade, no prototypes | Full layering, errors, tests, ops |
| Clean/Hexagonal/DDD/EDA | `domain`/`service`(ports)/adapters; events via Kafka |
| Mandatory layers (handler→service→repo→domain + DTO/middleware/config) | `internal/{handler,service,repository,domain,dto,config}`, `pkg/middleware` |
| Dependencies inward only | domain imports stdlib only; ports defined by service; verified by review |
| Context propagation everywhere | `ctx` threaded handler→service→repo→pgx |
| Structured logging, no fmt.Println | `pkg/logger` (slog JSON) with trace_id/request_id/service/user_id |
| Graceful shutdown | `cmd/server/main.go` signal + bounded drain of HTTP/gRPC |
| Dependency Injection, no global state | explicit constructor wiring in `main.go` |
| No hardcoded secrets | `pkg/config` env-only; required secrets fail fast |
| API envelope (success/error) | `pkg/httpx` |
| Pagination/filter/sort/validation | `pkg/pagination` + DTO `binding` tags |
| Proper HTTP status codes | `pkg/apperror` → status mapping |
| UUID PK, soft delete, audit cols | migrations `0001_init` |
| Indexes, migrations, FK constraints | `0001_init.up.sql` |
| No SELECT *, parameterized SQL | explicit column lists; `$n` placeholders |
| bcrypt password hashing | `internal/security` (cost 12) |
| Redis: TTL on every key, abstraction, invalidation | `pkg/cache` (Set requires TTL); perms cache invalidated on role change/logout |
| Kafka mandatory + envelope + naming | `pkg/kafka.Event`, `internal/events`, `docs/EVENTS.md` |
| JWT + refresh + RBAC + rate limit + input validation + SQLi + CORS | `pkg/jwt`, rotating refresh tokens, `pkg/middleware` |
| Passwords never returned/logged | `json:"-"` on hash; DTO projection drops secrets; test asserts |
| Tests: unit, repo, API; ≥80% target | domain/service/handler/pkg tests; CI enforces 80% |
| Observability: Prometheus, OTel, health | `pkg/observability`, `pkg/health` (`/health`,`/ready`,`/metrics`) |
| CI/CD: Dockerfile, compose, GH Actions (lint/test/security/build/docker) | `services/auth/Dockerfile`, `deploy/`, `.github/workflows/ci.yml` |
| Docs before code (design, folder, API, DB, impl) | `docs/AUTH_SERVICE.md` + this repo's docs |

## Known follow-ups (next increments)

- Lead, Customer, Task, Notification, Audit, AI services and the API Gateway.
- Outbox-based event publishing (helper seam exists) for exactly-once-ish guarantees.
- gRPC stub generation wired into CI once `buf` is added to the pipeline.
- Repository integration tests against a Postgres test container (scaffold ready;
  gate on `DATABASE_URL`).
