-- name: CreateEnterprise :one
WITH inserted_enterprise AS (
    INSERT INTO Enterprises (name, email, website)
    VALUES (
        sqlc.arg(enterprise_name),
        sqlc.arg(enterprise_email),
        sqlc.arg(enterprise_website)
    )
    ON CONFLICT (name) DO UPDATE SET
        email   = COALESCE(EXCLUDED.email,   Enterprises.email),
        website = COALESCE(EXCLUDED.website, Enterprises.website)
    RETURNING enterprise_id
)
INSERT INTO ManagerEnterprises (manager_id, enterprise_id)
SELECT sqlc.arg(requested_manager_id), ie.enterprise_id
FROM inserted_enterprise ie
ON CONFLICT (manager_id, enterprise_id) DO NOTHING
RETURNING enterprise_id;