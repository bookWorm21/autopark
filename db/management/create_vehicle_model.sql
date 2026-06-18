WITH admin_vehicle_model_input AS (SELECT
                                       -- обязательные поля
                                       'Toyota'::varchar(100)  AS brand_name,
                                       'Camry'::varchar(100)   AS model_name,
                                       'Легковой'::varchar(50) AS kind_name,
                                       NULL::integer           AS fuel_tank_capacity,
                                       NULL::smallint          AS length_mm,
                                       NULL::smallint          AS width_mm,
                                       NULL::smallint          AS height_mm,
                                       NULL::integer           AS payload_capacity_kg,
                                       NULL::smallint          AS passenger_capacity)
INSERT
INTO VehicleModels (brand_name, model_name, vehicle_kind_id, fuel_tank_capacity,
                    length_mm, width_mm, height_mm, payload_capacity_kg, passenger_capacity)
SELECT i.brand_name,
       i.model_name,
       vk.vehicle_kind_id,
       i.fuel_tank_capacity,
       i.length_mm,
       i.width_mm,
       i.height_mm,
       i.payload_capacity_kg,
       i.passenger_capacity
FROM admin_vehicle_model_input i
         JOIN VehicleKind vk ON vk.kind_name = i.kind_name
ON CONFLICT (brand_name, model_name) DO UPDATE SET vehicle_kind_id     = COALESCE(EXCLUDED.vehicle_kind_id, VehicleModels.vehicle_kind_id),
                                                   fuel_tank_capacity  = COALESCE(EXCLUDED.fuel_tank_capacity,
                                                                                  VehicleModels.fuel_tank_capacity),
                                                   length_mm           = COALESCE(EXCLUDED.length_mm, VehicleModels.length_mm),
                                                   width_mm            = COALESCE(EXCLUDED.width_mm, VehicleModels.width_mm),
                                                   height_mm           = COALESCE(EXCLUDED.height_mm, VehicleModels.height_mm),
                                                   payload_capacity_kg = COALESCE(EXCLUDED.payload_capacity_kg,
                                                                                  VehicleModels.payload_capacity_kg),
                                                   passenger_capacity  = COALESCE(EXCLUDED.passenger_capacity,
                                                                                  VehicleModels.passenger_capacity);