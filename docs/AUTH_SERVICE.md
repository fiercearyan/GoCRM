# Auth Service — Design & Implementation

This document follows the Constitution's mandated pre-implementation analysis: requirements → architecture → database → API contract → events → caching → security → tests → implementation → documentation.

## 1. Requirements

Multi-tenant identity and access management:
- Register an **organization** (tenant) together with its first **owner** user.
- **Login** with email + password → access token (short-lived JWT) + refresh token (long-lived, rotating).
- **Refresh** access tokens; **logout** (revoke refresh token / session).
- **User management** within a tenant (invite, list, get, update, disable) — gated by RBAC.
- **Role & permission management** — assign/revoke roles; resolve a user's effective permissions.
- Provide **gRPC** introspection (`ValidateToken`, `GetUserPermissions`, `GetUser`) so other services and the gateway can authorize requests without sharing the auth DB.
- Emit **events** (`user.created`, `auth.login`, …) for notification + audit.

## 2. Architecture impact

A new independently deployable service `services/auth` (module `github.com/gocrm/services/auth`) using the standard Hexagonal layering. It is the RBAC **source of truth**; other services depend on it via gRPC only. No other service writes to its database.

Layers: `domain` (Organization, User, Role, Permission, RefreshToken, invariants, domain errors) → `service` (use cases + ports) → adapters (`repository` Postgres, `events` Kafka, `handler` Gin, `grpc`). Wiring in `cmd/server/main.go`.

```mermaid
sequenceDiagram
    participant C as Client
    participant H as HTTP Handler
    participant S as AuthService (use case)
    participant R as UserRepository (Postgres)
    participant J as JWT signer
    participant K as Kafka producer
    C->>H: POST /api/v1/auth/login {email,password}
    H->>S: Login(ctx, cmd)
    S->>R: FindUserByEmail(ctx, org, email)
    R-->>S: user (with password_hash)
    S->>S: bcrypt.CompareHashAndPassword
    S->>R: ResolvePermissions(ctx, userID)
    S->>J: sign access + refresh
    S->>R: StoreRefreshToken(hash)
    S->>K: publish auth.login
    S-->>H: tokens + user
    H-->>C: 200 {success,data}
```

## 3. Database impact

New schema (see `migrations/0001_init.up.sql`): `organizations`, `users`, `roles`, `permissions`, `role_permissions`, `user_roles`, `refresh_tokens`. Standard columns + soft delete everywhere. Indexing per [`ER_DIAGRAM.md`](./ER_DIAGRAM.md#indexing-strategy-auth-implemented). Seed migration (`0002_seed.up.sql`) inserts global permissions and system roles.

## 4. API contract (REST)

Base path `/api/v1`. All responses use the standard envelope.

| Method | Path                         | Auth        | Permission       | Body / notes                                   |
|--------|------------------------------|-------------|------------------|------------------------------------------------|
| POST   | `/auth/register`             | none        | —                | `{organization_name, email, password, first_name, last_name}` → creates org + owner |
| POST   | `/auth/login`                | none        | —                | `{email, password, organization_slug}`         |
| POST   | `/auth/refresh`              | none        | —                | `{refresh_token}` → rotated tokens             |
| POST   | `/auth/logout`               | bearer      | —                | `{refresh_token}`                              |
| GET    | `/users`                     | bearer      | `user:read`      | pagination/sort/filter                         |
| POST   | `/users`                     | bearer      | `user:manage`    | invite user                                    |
| GET    | `/users/:id`                 | bearer      | `user:read`      |                                                |
| PATCH  | `/users/:id`                 | bearer      | `user:manage`    | update profile/status                          |
| POST   | `/users/:id/roles`           | bearer      | `role:manage`    | `{role_id}`                                    |
| DELETE | `/users/:id/roles/:roleId`   | bearer      | `role:manage`    |                                                |
| GET    | `/roles`                     | bearer      | `role:read`      |                                                |
| GET    | `/me`                        | bearer      | —                | current user + permissions                     |

Success:
```json
{ "success": true, "data": { "...": "..." }, "message": "Login successful" }
```
Error:
```json
{ "success": false, "error": { "code": "INVALID_CREDENTIALS", "message": "Email or password is incorrect" } }
```

Error codes: `VALIDATION_ERROR`, `INVALID_CREDENTIALS`, `UNAUTHENTICATED`, `FORBIDDEN`, `USER_NOT_FOUND`, `ORG_NOT_FOUND`, `EMAIL_TAKEN`, `TOKEN_EXPIRED`, `TOKEN_REVOKED`, `RATE_LIMITED`, `INTERNAL`.

## 5. API contract (gRPC)

`proto/auth/v1/auth.proto` → `AuthService`:
- `ValidateToken(ValidateTokenRequest) → (ValidateTokenResponse{user_id, organization_id, permissions[], valid})`
- `GetUserPermissions(GetUserPermissionsRequest{user_id}) → (PermissionsResponse{codes[]})`
- `GetUser(GetUserRequest{user_id}) → (User)`

## 6. Events produced

`user.created`, `user.updated`, `user.deleted`, `auth.login`, `auth.logout` — envelope per [`EVENTS.md`](./EVENTS.md). Publishing failures are logged and do not fail the request (fire-and-forget with retry); for stricter guarantees the outbox helper in `pkg/kafka` can be enabled.

## 7. Caching strategy (Redis)

| Key                                  | Value                       | TTL    | Invalidation                                  |
|--------------------------------------|-----------------------------|--------|-----------------------------------------------|
| `auth:perms:{user_id}`               | JSON list of permission codes | 5 min | on role assign/revoke for that user; on logout |
| `auth:user:{user_id}`                | user profile snapshot       | 5 min  | on user update/delete                         |
| `ratelimit:{scope}:{id}`             | token-bucket counter        | window | automatic via TTL                             |
| `auth:revoked_jti:{jti}`             | "1"                         | = token remaining TTL | set on logout / forced revoke      |

Every key has an explicit TTL (Constitution). Permission resolution is the hot path on every RBAC check across the platform, so it is cached and explicitly invalidated on role changes. Cache is read-through; a miss falls back to Postgres and repopulates.

## 8. Security considerations

- Passwords hashed with **bcrypt** (cost 12); never logged, never returned.
- Access JWT: short TTL (15 min), HS256/RS256 (configurable), claims `sub`, `org`, `roles`, `perms` (or resolved on validate), `jti`, `exp`, `iat`. Refresh tokens are opaque random 256-bit values, stored only as SHA-256 hashes, rotated on every use, with reuse-detection chain revocation.
- **RBAC** enforced by middleware using the required permission per route.
- **Rate limiting** on `/auth/login` and `/auth/register` (per-IP) and a global per-user bucket.
- **Input validation** via `go-playground/validator` on every DTO.
- **SQL injection** prevented by exclusively using parameterized queries (`pgx`); no string concatenation; no `SELECT *`.
- **CORS** configured via env allow-list.
- Sensitive fields (`password_hash`, raw tokens) are stripped from all responses and excluded from logs (the user domain type marshals without secrets).

## 9. Tests

- **Domain**: invariants (email normalization, password policy, status transitions).
- **Service (unit)**: use cases against in-memory fake repositories + fake producer + fake clock — covers login success/failure, refresh rotation, reuse detection, RBAC resolution, duplicate email.
- **Repository (integration)**: against a Postgres test container (skipped if `DATABASE_URL` unset).
- **Handler (API)**: `httptest` over the Gin engine with a fake service, asserting envelopes + status codes.
- Coverage target ≥ 80% (Constitution).

## 10. Configuration

All via environment (no secrets in code):

| Env var                     | Required | Default            | Meaning                              |
|-----------------------------|----------|--------------------|--------------------------------------|
| `AUTH_HTTP_ADDR`            | no       | `:8081`            | REST listen address                  |
| `AUTH_GRPC_ADDR`            | no       | `:9091`            | gRPC listen address                  |
| `DATABASE_URL`              | yes      | —                  | Postgres DSN                         |
| `REDIS_ADDR`                | no       | `localhost:6379`   | Redis address                        |
| `KAFKA_BROKERS`             | no       | (nop producer)     | comma-separated brokers              |
| `JWT_SIGNING_KEY`           | yes      | —                  | HMAC secret (or path for RS256)      |
| `JWT_ACCESS_TTL`            | no       | `15m`              | access token lifetime                |
| `JWT_REFRESH_TTL`           | no       | `720h`             | refresh token lifetime               |
| `CORS_ALLOWED_ORIGINS`      | no       | `*` (dev only)     | comma-separated origins              |
| `RATE_LIMIT_LOGIN_PER_MIN`  | no       | `10`               | login attempts/min/IP                |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | no     | (disabled)         | trace export                         |
| `LOG_LEVEL`                 | no       | `info`             | debug/info/warn/error                |

The service refuses to start if a **required** secret is missing (fail-fast).
