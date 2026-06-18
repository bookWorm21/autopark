-- name: UpdateVehicle :one
WITH validated_enterprise AS (
    SELECT m_ent.enterprise_id
    FROM ManagerEnterprises AS m_ent
    WHERE m_ent.manager_id = sqlc.arg(requested_manager_id)
      AND m_ent.enterprise_id = sqlc.arg(enterprise_id)
)
UPDATE Vehicles AS v
SET
    vehicle_number    = COALESCE(sqlc.narg(vehicle_number),    v.vehicle_number),
    country_of_origin = COALESCE(sqlc.narg(country_of_origin), v.country_of_origin),
    mileage           = COALESCE(sqlc.narg(mileage),           v.mileage),
    manufacture_year  = COALESCE(sqlc.narg(manufacture_year),  v.manufacture_year),
    price_amount      = COALESCE(sqlc.narg(price_amount),      v.price_amount),
    price_currency    = COALESCE(sqlc.narg(price_currency),    v.price_currency),
    model_id          = COALESCE(sqlc.narg(model_id),          v.model_id),
    enterprise_id     = COALESCE(sqlc.narg(enterprise_id),     v.enterprise_id)
WHERE v.vehicle_id = sqlc.arg(requested_vehicle_id)
  AND (SELECT COUNT(*) FROM validated_enterprise) > 0
  AND EXISTS (
      SELECT 1
      FROM ManagerEnterprises AS m_ent
      WHERE m_ent.manager_id = sqlc.arg(requested_manager_id)
        AND m_ent.enterprise_id = v.enterprise_id
  )
RETURNING v.vehicle_id;