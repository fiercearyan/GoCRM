# GoCRM — Kafka Event Catalog

All events share the Constitution's mandatory envelope. Every consumer is idempotent (dedupe by `event_id`).

## Envelope

```json
{
  "event_id": "uuid-v4",
  "event_type": "lead.created",
  "timestamp": "2026-06-18T10:00:00Z",
  "source": "lead-service",
  "version": 1,
  "tenant_id": "uuid",
  "actor_id": "uuid",
  "trace_id": "w3c-trace-id",
  "payload": { }
}
```

`version`, `tenant_id`, `actor_id`, and `trace_id` are additive extensions to the minimum required envelope (`event_id`, `event_type`, `timestamp`, `source`, `payload`) — they are mandatory in GoCRM for multi-tenancy and traceability. The Go type is `pkg/kafka.Event`.

## Topics & naming

One topic per event type, named exactly as the event type (e.g. topic `lead.created`). Partitioned by `tenant_id` so per-tenant ordering is preserved. Naming convention: `<aggregate>.<past-tense-verb>`.

| Topic                  | Producer            | Key consumers                         | Payload summary                                  |
|------------------------|---------------------|---------------------------------------|--------------------------------------------------|
| `user.created`         | auth-service        | notification, audit                   | user id, org id, email, roles                    |
| `user.updated`         | auth-service        | audit                                 | user id, changed fields                          |
| `user.deleted`         | auth-service        | lead, task, audit                     | user id (downstream reassign)                    |
| `auth.login`           | auth-service        | notification, audit                   | user id, ip, user agent                          |
| `auth.logout`          | auth-service        | audit                                 | user id, session id                              |
| `lead.created`         | lead-service        | ai, audit                             | lead id, owner, source                           |
| `lead.updated`         | lead-service        | ai, audit                             | lead id, changed fields                          |
| `lead.assigned`        | lead-service        | notification, audit                   | lead id, assignee id                             |
| `lead.converted`       | lead-service        | customer, notification, audit         | lead id → new customer payload                   |
| `customer.created`     | customer-service    | notification, audit                   | customer id, org id                              |
| `task.assigned`        | task-service        | notification, audit                   | task id, assignee id, due_at                     |
| `task.due_soon`        | task-service (cron) | notification, audit                   | task id, assignee id                             |
| `notification.created` | notification-service| audit                                 | notification id, recipient                       |
| `ai.lead_scored`       | ai-service          | lead, audit                           | lead id, score, rationale                        |

## Example payloads

`user.created`:
```json
{ "user_id": "…", "organization_id": "…", "email": "a@b.com", "roles": ["sales_rep"] }
```

`lead.converted`:
```json
{ "lead_id": "…", "organization_id": "…", "customer": { "name": "Acme", "industry": "SaaS" } }
```

## Delivery semantics
- **At-least-once.** Producers retry; consumers dedupe on `event_id` (a `processed_events` table or Redis set with TTL).
- **Ordering** is guaranteed per tenant per topic via partition key = `tenant_id`.
- **Schema evolution** is additive only; breaking changes bump `version` and run as a parallel topic.
- **Transactional outbox** (optional, provided in `pkg/kafka`) avoids the dual-write problem: the event is written to an `outbox` table in the same DB transaction as the state change, then a relay publishes it.

## Auth Service events (implemented)
The Auth service publishes `user.created`, `user.updated`, `user.deleted`, `auth.login`, `auth.logout` through `pkg/kafka.Producer`, using `internal/events`. In local/dev without a broker, a `NopProducer` is injected so the service runs standalone.
