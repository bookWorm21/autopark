-- name: DeleteEnterprise :one
WITH check_access AS (
    SELECT 1 FROM ManagerEnterprises AS me
    WHERE me.manager_id = sqlc.arg(requested_manager_id)
      AND me.enterprise_id = sqlc.arg(requested_enterprise_id)
),
deleted_manager_enterprises AS (
    DELETE FROM ManagerEnterprises AS me
    WHERE me.manager_id = sqlc.arg(requested_manager_id)
      AND me.enterprise_id = sqlc.arg(requested_enterprise_id)
      AND EXISTS (SELECT 1 FROM check_access)
    RETURNING me.enterprise_id
),
deleted_enterprise AS (
    DELETE FROM Enterprises AS e
    WHERE e.enterprise_id = sqlc.arg(requested_enterprise_id)
      AND EXISTS (SELECT 1 FROM check_access)
    RETURNING e.enterprise_id
)
SELECT enterprise_id FROM deleted_enterprise;