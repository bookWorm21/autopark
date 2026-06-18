-- name: CreateVehicle :one
WITH validated_enterprise AS (
    SELECT m_ent.enterprise_id
    FROM ManagerEnterprises AS m_ent
    WHERE m_ent.manager_id = sqlc.arg(requested_manager_id)
      AND m_ent.enterprise_id = sqlc.arg(enterprise_id)
)
INSERT INTO Vehicles (
    vehicle_number,
    country_of_origin,
    mileage,
    manufacture_year,
    price_amount,
    price_currency,
    model_id,
    enterprise_id
)
SELECT
    sqlc.arg(vehicle_number),
    sqlc.arg(country_of_origin),
    sqlc.arg(mileage),
    sqlc.arg(manufacture_year),
    sqlc.arg(price_amount),
    sqlc.arg(price_currency),
    sqlc.arg(model_id),
    sqlc.arg(enterprise_id)
WHERE (SELECT COUNT(*) FROM validated_enterprise) > 0
RETURNING vehicle_id;