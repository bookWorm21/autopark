-- name: GetDriversRaw :one
SELECT JSON_AGG(
               JSON_BUILD_OBJECT(
                       'driver_id', d.driver_id,
                       'surname', d.surname,
                       'firstname', d.first_name,
                       'salary', d.salary,
                       'salary_currency', d.salary_currency,
                       'year_of_birth', d.year_of_birth,
                       'enterprise_id', d.enterprise_id,
                       'active_vehicle_id', COALESCE((SELECT dv.vehicle_id
                                                      FROM drivervehicles as dv
                                                      WHERE dv.driver_id = d.driver_id
                                                        AND dv.active
                                                      LIMIT 1), -1),
                       'vehicles_ids', COALESCE((SELECT JSON_AGG(dv.vehicle_id)
                                                 FROM drivervehicles as dv
                                                 WHERE dv.driver_id = d.driver_id), '[]'::JSON)
               )
       ) as drivers
FROM drivers as d
         LEFT JOIN managerenterprises as m_ent
                   ON d.enterprise_id = m_ent.enterprise_id
WHERE m_ent.manager_id = sqlc.arg(requested_manager_id);

-- name: GetDriverById :one
SELECT JSON_AGG(
               JSON_BUILD_OBJECT(
                       'driver_id', d.driver_id,
                       'surname', d.surname,
                       'firstname', d.first_name,
                       'salary', d.salary,
                       'salary_currency', d.salary_currency,
                       'year_of_birth', d.year_of_birth,
                       'enterprise_id', d.enterprise_id,
                       'active_vehicle_id', COALESCE((SELECT dv.vehicle_id
                                                      FROM drivervehicles as dv
                                                      WHERE dv.driver_id = d.driver_id
                                                        AND dv.active
                                                      LIMIT 1), -1),
                       'vehicles_ids', COALESCE((SELECT JSON_AGG(dv.vehicle_id)
                                                 FROM drivervehicles as dv
                                                 WHERE dv.driver_id = d.driver_id), '[]'::JSON)
               )
       ) as drivers
FROM drivers as d
         LEFT JOIN managerenterprises as m_ent
                   ON d.enterprise_id = m_ent.enterprise_id
WHERE m_ent.manager_id = sqlc.arg(requested_manager_id)
  AND d.driver_id = sqlc.arg(requested_driver_id);