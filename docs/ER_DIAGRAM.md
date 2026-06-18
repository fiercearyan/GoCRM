# GoCRM — Data Model & ER Diagrams

Database-per-service. Every table follows the Constitution's standard columns:
`id UUID PK`, `created_at`, `updated_at`, `created_by`, `updated_by`, `deleted_at` (soft delete), and — where tenant-scoped — `organization_id`.

## Auth Service schema (implemented)

```mermaid
erDiagram
    ORGANIZATIONS ||--o{ USERS : "has"
    ORGANIZATIONS ||--o{ ROLES : "defines"
    USERS ||--o{ USER_ROLES : "assigned"
    ROLES ||--o{ USER_ROLES : "granted to"
    ROLES ||--o{ ROLE_PERMISSIONS : "has"
    PERMISSIONS ||--o{ ROLE_PERMISSIONS : "in"
    USERS ||--o{ REFRESH_TOKENS : "owns"

    ORGANIZATIONS {
        uuid id PK
        string name
        string slug UK
        string plan
        bool is_active
        timestamptz created_at
        timestamptz updated_at
        uuid created_by
        uuid updated_by
        timestamptz deleted_at
    }
    USERS {
        uuid id PK
        uuid organization_id FK
        string email "UK per org"
        string password_hash "bcrypt"
        string first_name
        string last_name
        string status "active|invited|disabled"
        timestamptz last_login_at
        timestamptz created_at
        timestamptz updated_at
        uuid created_by
        uuid updated_by
        timestamptz deleted_at
    }
    ROLES {
        uuid id PK
        uuid organization_id FK "null = system role"
        string name "UK per org"
        string description
        bool is_system
        timestamptz created_at
        timestamptz updated_at
        uuid created_by
        uuid updated_by
        timestamptz deleted_at
    }
    PERMISSIONS {
        uuid id PK
        string code UK "e.g. lead:create"
        string description
    }
    ROLE_PERMISSIONS {
        uuid role_id FK
        uuid permission_id FK
    }
    USER_ROLES {
        uuid user_id FK
        uuid role_id FK
        timestamptz assigned_at
        uuid assigned_by
    }
    REFRESH_TOKENS {
        uuid id PK
        uuid user_id FK
        uuid organization_id FK
        string token_hash "sha256, never plaintext"
        string user_agent
        string ip_address
        timestamptz expires_at
        timestamptz revoked_at
        timestamptz created_at
    }
```

### Notes
- **Email uniqueness** is per-organization: `UNIQUE (organization_id, lower(email)) WHERE deleted_at IS NULL`.
- **Refresh tokens** are stored only as SHA-256 hashes; the plaintext is returned to the client once. Rotation: on refresh, the presented token is revoked and a new one issued. Reuse of a revoked token revokes the whole chain (theft detection).
- **System roles** (`owner`, `admin`, `manager`, `sales_rep`, `read_only`) are seeded with `organization_id = NULL` + `is_system = true` and cannot be edited/deleted by tenants.
- **Permissions** are global codes (`<resource>:<action>`), e.g. `lead:create`, `customer:read`, `user:manage`, `role:manage`.

## Cross-service entities (planned, for context)

```mermaid
erDiagram
    LEADS ||--o{ LEAD_ACTIVITIES : "logs"
    LEADS ||--o{ NOTES : "has"
    LEADS ||--o| CUSTOMERS : "converts to"
    CUSTOMERS ||--o{ CONTACTS : "has"
    CUSTOMERS ||--o{ NOTES : "has"
    TASKS }o--|| USERS : "assigned to"
    TASKS }o--o| LEADS : "about"
    TASKS }o--o| CUSTOMERS : "about"

    LEADS {
        uuid id PK
        uuid organization_id
        uuid owner_id "assigned user"
        string name
        string email
        string company
        string status "new|contacted|qualified|converted|lost"
        int ai_score "0-100, nullable"
        string source
    }
    CUSTOMERS {
        uuid id PK
        uuid organization_id
        uuid converted_from_lead_id "nullable"
        string name
        string industry
        string tier
    }
    TASKS {
        uuid id PK
        uuid organization_id
        uuid assignee_id
        string title
        string status "open|in_progress|done"
        timestamptz due_at
        string related_type "lead|customer|none"
        uuid related_id
    }
    NOTES {
        uuid id PK
        uuid organization_id
        uuid author_id
        string entity_type "lead|customer"
        uuid entity_id
        text body
    }
```

## Indexing strategy (Auth, implemented)

See `services/auth/migrations/`. Summary:

| Table            | Index                                                              | Why                                            |
|------------------|-------------------------------------------------------------------|------------------------------------------------|
| organizations    | `UNIQUE(slug) WHERE deleted_at IS NULL`                           | tenant lookup by slug; soft-delete aware       |
| users            | `UNIQUE(organization_id, lower(email)) WHERE deleted_at IS NULL`  | login + dup prevention, case-insensitive       |
| users            | `(organization_id) WHERE deleted_at IS NULL`                      | tenant-scoped list/pagination                  |
| user_roles       | `PRIMARY KEY(user_id, role_id)`, `(role_id)`                      | join both directions                           |
| role_permissions | `PRIMARY KEY(role_id, permission_id)`, `(permission_id)`          | permission resolution                          |
| refresh_tokens   | `UNIQUE(token_hash)`, `(user_id)`, `(expires_at)`                 | validation, per-user revoke, TTL sweeps        |
| permissions      | `UNIQUE(code)`                                                    | code lookup                                    |

General rules (Constitution): every FK is indexed; every list query is backed by a composite index on `(organization_id, <sort/filter col>)`; partial indexes exclude soft-deleted rows.
