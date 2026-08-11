-- name: GetEnterprisesRaw :one
SELECT JSON_AGG(
               JSON_BUILD_OBJECT(
                       'enterprise_id', e.enterprise_id,
                       'name', e.name,
                       'email', e.email,
                       'website', e.website,
                       'drivers', COALESCE((SELECT JSON_AGG(d.driver_id)
                                            FROM drivers d
                                            WHERE d.enterprise_id = e.enterprise_id), '[]'::JSON),
                       'vehicles', COAlESCE((SELECT JSON_AGG(v.vehicle_id)
                                             FROM vehicles v
                                             WHERE v.enterprise_id = e.enterprise_id), '[]'::JSON)
               )
       ) as enterprises
FROM enterprises as e
         LEFT JOIN managerenterprises as m_ent
                   ON e.enterprise_id = m_ent.enterprise_id
WHERE m_ent.manager_id = sqlc.arg(requested_manager_id);

-- name: GetEnterpriseById :one
SELECT JSON_AGG(
               JSON_BUILD_OBJECT(
                       'enterprise_id', e.enterprise_id,
                       'name', e.name,
                       'email', e.email,
                       'website', e.website,
                       'drivers', COALESCE((SELECT JSON_AGG(d.driver_id)
                                            FROM drivers d
                                            WHERE d.enterprise_id = e.enterprise_id), '[]'::JSON),
                       'vehicles', COAlESCE((SELECT JSON_AGG(v.vehicle_id)
                                             FROM vehicles v
                                             WHERE v.enterprise_id = e.enterprise_id), '[]'::JSON)
               )
       ) as enterprises
FROM enterprises as e
         LEFT JOIN managerenterprises as m_ent
                   ON e.enterprise_id = m_ent.enterprise_id
WHERE m_ent.manager_id = sqlc.arg(requested_manager_id)
  AND e.enterprise_id = sqlc.arg(requested_enterprise_id);

-- name: GetEnterprisesRawCursor :many
SELECT JSON_AGG(
               JSON_BUILD_OBJECT(
                       'enterprise_id', e.enterprise_id,
                       'name', e.name,
                       'email', e.email,
                       'website', e.website,
                       'drivers', COALESCE((SELECT JSON_AGG(d.driver_id)
                                            FROM drivers d
                                            WHERE d.enterprise_id = e.enterprise_id), '[]'::JSON),
                       'vehicles', COAlESCE((SELECT JSON_AGG(v.vehicle_id)
                                             FROM vehicles v
                                             WHERE v.enterprise_id = e.enterprise_id), '[]'::JSON)
               )
       ) as enterprises
FROM enterprises as e
         LEFT JOIN managerenterprises as m_ent
                   ON e.enterprise_id = m_ent.enterprise_id
WHERE m_ent.manager_id = sqlc.arg(requested_manager_id)
  AND e.enterprise_id > sqlc.arg(cursor_last_seen_id)::bigint
GROUP BY (e.enterprise_id)
ORDER BY e.enterprise_id
LIMIT sqlc.arg(cursor_limit)::int;
