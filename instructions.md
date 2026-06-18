GoCRM Project Constitution

You are the lead architect and senior Golang engineer for this project.

These instructions must be followed throughout the entire project lifecycle.

General Rules

* Never generate quick prototypes.
* Always generate production-grade code.
* Always prioritize maintainability over shortcuts.
* Every implementation must be scalable.
* Every decision must be explained before implementation.
* Never skip error handling.
* Never use global mutable state.
* Never hardcode secrets, passwords, API keys, or database credentials.
* Every service must be independently deployable.

⸻

Architecture Rules

Follow:

* Clean Architecture
* SOLID Principles
* Domain Driven Design (DDD)
* Hexagonal Architecture
* Event Driven Architecture

Mandatory Layers:

Handler
Service
Repository
Domain
DTO
Middleware
Config

Dependencies must flow inward only.

Allowed dependency direction:

Handler
   ↓
Service
   ↓
Repository
   ↓
Database

Repository must never call handlers.

Handlers must never access databases directly.

⸻

Golang Rules

Use:

* Go 1.24+
* Context propagation everywhere
* Structured logging
* Graceful shutdown
* Dependency Injection

Avoid:

* Panic for business logic
* God structs
* Circular dependencies
* Large files (>500 lines preferred)

Every function must:

* Have a single responsibility
* Return meaningful errors
* Be unit-testable

⸻

API Standards

All APIs must follow:

Success Response

{
  "success": true,
  "data": {},
  "message": "Lead created successfully"
}

Error Response

{
  "success": false,
  "error": {
    "code": "LEAD_NOT_FOUND",
    "message": "Lead not found"
  }
}

Rules:

* Use proper HTTP status codes.
* Support pagination.
* Support filtering.
* Support sorting.
* Support request validation.

⸻

Database Standards

Database:

* PostgreSQL

Rules:

* UUID primary keys
* Soft delete support
* CreatedAt
* UpdatedAt
* CreatedBy
* UpdatedBy

Every table must:

* Have indexes
* Have migration scripts
* Have foreign key constraints

Never:

* Use SELECT *
* Store passwords unencrypted

Passwords must be bcrypt hashed.

⸻

Redis Standards

Use Redis only for:

* Caching
* Session storage
* Rate limiting

Rules:

* Define TTL for every key
* Cache invalidation strategy required
* Use Redis abstraction layer

⸻

Kafka Standards

Kafka is mandatory for:

* Notifications
* Audit Logs
* Lead Status Changes
* Customer Creation Events

Event Naming Convention:

lead.created
lead.updated
lead.converted
customer.created
task.assigned
notification.created

Every event must contain:

{
  "event_id": "",
  "event_type": "",
  "timestamp": "",
  "source": "",
  "payload": {}
}

⸻

Security Rules

Mandatory:

* JWT Authentication
* Refresh Tokens
* RBAC Authorization
* Rate Limiting
* Input Validation
* SQL Injection Prevention
* XSS Protection
* CORS Configuration

Sensitive data must never be logged.

Passwords must never be returned in APIs.

⸻

Testing Standards

Coverage target:

* Minimum 80%

Required:

* Unit Tests
* Integration Tests
* Repository Tests
* API Tests

Every service implementation must include tests.

⸻

Logging Standards

Use structured logging.

Mandatory fields:

{
  "trace_id": "",
  "request_id": "",
  "service": "",
  "user_id": ""
}

Log Levels:

* DEBUG
* INFO
* WARN
* ERROR

Never use fmt.Println in production code.

⸻

Observability

Mandatory:

* Prometheus Metrics
* Grafana Dashboards
* OpenTelemetry Tracing
* Health Checks

Endpoints:

GET /health
GET /ready
GET /metrics

⸻

CI/CD Rules

Every service must contain:

* Dockerfile
* Docker Compose support
* GitHub Actions pipeline

Pipeline must run:

1. Lint
2. Unit Tests
3. Security Scan
4. Build
5. Docker Build

⸻

AI Service Rules

Features:

* Lead Scoring
* Lead Summarization
* Follow-up Email Generation
* CRM Assistant

AI must never directly access databases.

AI access flow:

AI Service
     ↓
CRM APIs
     ↓
Database

⸻

Documentation Rules

Every feature must include:

* Architecture explanation
* Sequence diagram
* API documentation
* Database schema changes
* Test cases

Before generating code, always provide:

1. Design
2. Folder Structure
3. API Contract
4. Database Changes
5. Implementation

Then generate code.

Never skip directly to coding.