-- Seed global permissions and immutable system roles (organization_id IS NULL).
-- Idempotent: safe to re-run.

BEGIN;

INSERT INTO permissions (code, description) VALUES
    ('*',               'Full access (wildcard)'),
    ('user:read',       'View users'),
    ('user:manage',     'Create and update users'),
    ('role:read',       'View roles'),
    ('role:manage',     'Assign and revoke roles'),
    ('lead:read',       'View leads'),
    ('lead:create',     'Create leads'),
    ('lead:update',     'Update leads'),
    ('lead:delete',     'Delete leads'),
    ('lead:convert',    'Convert leads to customers'),
    ('customer:read',   'View customers'),
    ('customer:create', 'Create customers'),
    ('customer:update', 'Update customers'),
    ('task:read',       'View tasks'),
    ('task:create',     'Create tasks'),
    ('task:update',     'Update tasks'),
    ('note:read',       'View notes'),
    ('note:create',     'Create notes'),
    ('audit:read',      'View audit logs'),
    ('analytics:read',  'View analytics dashboard')
ON CONFLICT (code) DO NOTHING;

INSERT INTO roles (name, description, is_system, organization_id) VALUES
    ('owner',     'Organization owner with full access', true, NULL),
    ('admin',     'Administrator',                       true, NULL),
    ('manager',   'Sales manager',                       true, NULL),
    ('sales_rep', 'Sales representative',                true, NULL),
    ('read_only', 'Read-only access',                    true, NULL)
ON CONFLICT DO NOTHING;

-- owner => wildcard
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r CROSS JOIN permissions p
WHERE r.name = 'owner' AND r.organization_id IS NULL AND p.code = '*'
ON CONFLICT DO NOTHING;

-- admin => user/role management + all CRM resources
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r CROSS JOIN permissions p
WHERE r.name = 'admin' AND r.organization_id IS NULL
  AND p.code IN ('user:read','user:manage','role:read','role:manage',
                 'lead:read','lead:create','lead:update','lead:delete','lead:convert',
                 'customer:read','customer:create','customer:update',
                 'task:read','task:create','task:update',
                 'note:read','note:create','audit:read','analytics:read')
ON CONFLICT DO NOTHING;

-- manager => CRM resources + analytics + read users
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r CROSS JOIN permissions p
WHERE r.name = 'manager' AND r.organization_id IS NULL
  AND p.code IN ('user:read',
                 'lead:read','lead:create','lead:update','lead:convert',
                 'customer:read','customer:create','customer:update',
                 'task:read','task:create','task:update',
                 'note:read','note:create','analytics:read')
ON CONFLICT DO NOTHING;

-- sales_rep => own day-to-day CRM work
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r CROSS JOIN permissions p
WHERE r.name = 'sales_rep' AND r.organization_id IS NULL
  AND p.code IN ('lead:read','lead:create','lead:update',
                 'customer:read','customer:create','customer:update',
                 'task:read','task:create','task:update',
                 'note:read','note:create')
ON CONFLICT DO NOTHING;

-- read_only => read everything that matters
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r CROSS JOIN permissions p
WHERE r.name = 'read_only' AND r.organization_id IS NULL
  AND p.code IN ('user:read','role:read','lead:read','customer:read','task:read','note:read','analytics:read')
ON CONFLICT DO NOTHING;

COMMIT;
