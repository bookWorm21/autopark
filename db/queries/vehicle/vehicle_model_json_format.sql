-- name: GetVehiclesModelsRaw :one
SELECT JSON_AGG(
               JSON_BUILD_OBJECT(
                       'model_id', vm.model_id,
                       'model_name', vm.model_name,
                       'brand_name', vm.brand_name,
                       'kind', vk.kind_name,
                       'description', vk.description
               )
       ) AS vehicles_models
FROM vehiclemodels as vm
         LEFT JOIN vehiclekind as vk
                   ON vm.vehicle_kind_id = vk.vehicle_kind_id;