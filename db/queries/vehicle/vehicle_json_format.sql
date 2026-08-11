-- name: GetVehiclesRaw :one
SELECT JSON_AGG(
               JSON_BUILD_OBJECT(
                       'vehicle_id', v.vehicle_id,
                       'enterprise_id', v.enterprise_id,
                       'vehicle_number', v.vehicle_number,
                       'model_id', v.model_id,
                       'manufacture_year', v.manufacture_year,
                       'country_of_origin', v.country_of_origin,
                       'mileage', v.mileage,
                       'price_amount', v.price_amount,
                       'price_currency', v.price_currency
               )
       ) AS vehicles
FROM vehicles AS v
         LEFT JOIN managerenterprises as m_ent
                   ON v.enterprise_id = m_ent.enterprise_id
WHERE m_ent.manager_id = sqlc.arg(requested_manager_id);

-- name: GetVehicleById :one
SELECT JSON_AGG(
               JSON_BUILD_OBJECT(
                       'vehicle_id', v.vehicle_id,
                       'enterprise_id', v.enterprise_id,
                       'vehicle_number', v.vehicle_number,
                       'model_id', v.model_id,
                       'manufacture_year', v.manufacture_year,
                       'country_of_origin', v.country_of_origin,
                       'mileage', v.mileage,
                       'price_amount', v.price_amount,
                       'price_currency', v.price_currency
               )
       ) AS vehicles
FROM vehicles AS v
         LEFT JOIN managerenterprises as m_ent
                   ON v.enterprise_id = m_ent.enterprise_id
WHERE m_ent.manager_id = sqlc.arg(requested_manager_id)
  AND v.vehicle_id = sqlc.arg(requested_vehicle_id);

-- name: GetVehiclesRawCursor :many
SELECT JSON_AGG(
               JSON_BUILD_OBJECT(
                       'vehicle_id', v.vehicle_id,
                       'enterprise_id', v.enterprise_id,
                       'vehicle_number', v.vehicle_number,
                       'model_id', v.model_id,
                       'manufacture_year', v.manufacture_year,
                       'country_of_origin', v.country_of_origin,
                       'mileage', v.mileage,
                       'price_amount', v.price_amount,
                       'price_currency', v.price_currency
               )
       ) AS vehicles
FROM vehicles AS v
         LEFT JOIN managerenterprises as m_ent
                   ON v.enterprise_id = m_ent.enterprise_id
WHERE m_ent.manager_id = sqlc.arg(requested_manager_id)
  AND v.vehicle_id > sqlc.arg(cursor_last_seen_id)::bigint
GROUP BY v.vehicle_id
ORDER BY v.vehicle_id
LIMIT sqlc.arg(cursor_limit)::int;