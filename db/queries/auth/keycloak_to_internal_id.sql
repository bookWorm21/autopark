-- name: GetUserIDByKeycloakID :one
SELECT users.id
FROM users
WHERE users.keycloak_id = sqlc.arg(requested_id);