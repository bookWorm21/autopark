-- name: UpdateEnterprise :one
UPDATE Enterprises AS e
SET
    name    = COALESCE(sqlc.narg(enterprise_name),    e.name),
    email   = COALESCE(sqlc.narg(enterprise_email),   e.email),
    website = COALESCE(sqlc.narg(enterprise_website), e.website)
WHERE e.enterprise_id = sqlc.arg(requested_enterprise_id)
  AND EXISTS (
      SELECT 1
      FROM ManagerEnterprises AS m_ent
      WHERE m_ent.manager_id = sqlc.arg(requested_manager_id)
        AND m_ent.enterprise_id = e.enterprise_id
  )
RETURNING e.enterprise_id;