-- name: DeleteVehicle :one
DELETE FROM Vehicles AS v
    USING ManagerEnterprises AS m_ent
WHERE v.enterprise_id = m_ent.enterprise_id
  AND m_ent.manager_id = sqlc.arg(requested_manager_id)
  AND v.vehicle_id = sqlc.arg(requested_vehicle_id)
RETURNING v.vehicle_id;