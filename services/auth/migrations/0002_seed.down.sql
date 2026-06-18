BEGIN;

DELETE FROM role_permissions
WHERE role_id IN (SELECT id FROM roles WHERE is_system = true AND organization_id IS NULL);

DELETE FROM roles WHERE is_system = true AND organization_id IS NULL;

DELETE FROM permissions WHERE code IN (
    '*','user:read','user:manage','role:read','role:manage',
    'lead:read','lead:create','lead:update','lead:delete','lead:convert',
    'customer:read','customer:create','customer:update',
    'task:read','task:create','task:update',
    'note:read','note:create','audit:read','analytics:read'
);

COMMIT;
