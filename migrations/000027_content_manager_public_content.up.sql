INSERT INTO role_permissions(role_id, permission_id, scope)
SELECT r.id, p.id, 'BATCH'
FROM roles r
JOIN permissions p ON p.code = 'public_content.contribute' AND p.scope = 'BATCH'
WHERE r.code = 'CONTENT_MANAGER' AND r.scope = 'BATCH'
ON CONFLICT (role_id, permission_id) DO NOTHING;
