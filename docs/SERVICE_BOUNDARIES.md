# GoCRM — Service Boundaries

Each service is independently deployable, owns its own database, and exposes a REST API (via the gateway), optional gRPC for synchronous internal calls, and publishes/consumes Kafka events.

## API Gateway
- **Owns:** edge routing, TLS termination, request-id origination, global rate limiting, JWT pre-validation (fast reject), CORS.
- **Does not own:** business logic or data. Pure reverse proxy + cross-cutting edge concerns.
- **Talks to:** all services (REST upstream); Auth service (gRPC) for token introspection if doing edge auth.

## Auth Service  ✅ (implemented)
- **Owns:** organizations (tenants), users, roles, permissions, role assignments, refresh-token/session store.
- **Responsibilities:** registration of an organization + owner user, login, token refresh, logout, user CRUD within a tenant, role/permission management, JWT issuance, RBAC source of truth.
- **Exposes:** REST (`/api/v1/auth/*`, `/api/v1/users/*`, `/api/v1/roles/*`) and gRPC `AuthService` (`ValidateToken`, `GetUserPermissions`, `GetUser`) used by other services and the gateway.
- **Publishes:** `user.created`, `user.updated`, `user.deleted`, `auth.login`, `auth.logout`.
- **Consumes:** none.

## Lead Service ⏳
- **Owns:** leads, lead activities, lead notes, lead status history.
- **Responsibilities:** lead CRUD, assignment, status transitions, conversion to customer.
- **Exposes:** REST `/api/v1/leads/*`; gRPC `LeadService.GetLead` for AI service.
- **Publishes:** `lead.created`, `lead.updated`, `lead.converted`, `lead.assigned`, `note.created`.
- **Consumes:** `user.deleted` (reassign/unassign leads).

## Customer Service ⏳
- **Owns:** customers (accounts), contacts, customer notes.
- **Responsibilities:** customer CRUD; created automatically on `lead.converted`.
- **Publishes:** `customer.created`, `customer.updated`.
- **Consumes:** `lead.converted` (materialize a customer from the converted lead).

## Task Service ⏳
- **Owns:** tasks, task assignments, due dates, reminders, task–entity links (lead/customer).
- **Publishes:** `task.created`, `task.assigned`, `task.completed`, `task.due_soon`.
- **Consumes:** `user.deleted` (reassign tasks).

## Notification Service ⏳
- **Owns:** notification records, delivery channels (in-app/email), user preferences.
- **Responsibilities:** turn events into notifications; deliver; track read state.
- **Publishes:** `notification.created`.
- **Consumes:** `task.assigned`, `task.due_soon`, `lead.assigned`, `customer.created`, `auth.login` (security alerts) — fan-in from the whole platform.

## Audit Service ⏳
- **Owns:** the immutable audit log (append-only).
- **Responsibilities:** persist a normalized record for **every** event on the bus; expose query/search API for compliance.
- **Consumes:** **all** topics (wildcard subscription) — it is the system of record for "who did what when".
- **Publishes:** none.

## AI Assistant Service ⏳
- **Owns:** no CRM data. Owns only its own prompt templates, chat sessions, and cached inferences.
- **Responsibilities:** lead scoring, lead summarization, follow-up email generation, CRM chat assistant, natural-language→SQL.
- **Hard rule (Constitution):** AI **never** touches CRM databases. It reads data exclusively through the other services' gRPC/REST APIs. NL→SQL output is validated and executed only against a read-only, tenant-scoped reporting endpoint — never raw DB access.
- **Talks to:** Lead/Customer/Task services (read APIs), pluggable `LLMProvider`.
- **Publishes:** `ai.lead_scored`, `ai.email_drafted`.
- **Consumes:** `lead.created`, `lead.updated` (trigger async scoring).

## Boundary principles
1. A service may only write its own database.
2. Synchronous cross-service reads → gRPC. Asynchronous reactions → Kafka.
3. The tenant boundary (`organization_id`) is enforced in every service, in every query.
4. Shared code lives only in `pkg/` (no business logic there) — never share a domain package across services.
