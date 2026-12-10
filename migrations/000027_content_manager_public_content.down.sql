DELETE FROM role_permissions rp
USING roles r, permissions p
WHERE rp.role_id = r.id
  AND rp.permission_id = p.id
  AND r.code = 'CONTENT_MANAGER'
  AND r.scope = 'BATCH'
  AND p.code = 'public_content.contribute'
  AND p.scope = 'BATCH';
