-- name: LinkDriverToVehicle :exec
INSERT INTO DriverVehicles (driver_id, vehicle_id, active)
VALUES ($1, $2, true)
ON CONFLICT (driver_id, vehicle_id) DO UPDATE SET active = true;