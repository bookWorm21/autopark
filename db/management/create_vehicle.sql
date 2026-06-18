WITH admin_vehicle_input
         as (SELECT 'А123БВ777'::varchar(15) as vehicle_number,
                    ''::bigint as enterprise_id,
                    NULL::varchar(100)       as country_of_origin,
                    NULL::integer            as mileage,
                    NULL::smallint           as manufacture_year,
                    NULL::bigint             as price_amount,
                    NULL::varchar(3)         as price_currency,
                    NULL::varchar(100)       as brand_name,
                    NULL::varchar(100)       as model_name)

INSERT
INTO Vehicles (vehicle_number, country_of_origin, mileage, manufacture_year, price_amount, price_currency, model_id, enterprise_id)
SELECT inp.vehicle_number,
       inp.country_of_origin,
       inp.mileage,
       inp.manufacture_year,
       inp.price_amount,
       inp.price_currency,
       vm.model_id,
       inp.enterprise_id

FROM admin_vehicle_input inp
         JOIN VehicleModels vm
              ON inp.brand_name = vm.brand_name AND inp.model_name = vm.model_name
ON CONFLICT (vehicle_number) DO UPDATE SET country_of_origin = COALESCE(EXCLUDED.country_of_origin, Vehicles.country_of_origin),
                                           mileage           = COALESCE(EXCLUDED.mileage, Vehicles.mileage),
                                           manufacture_year  = COALESCE(EXCLUDED.manufacture_year, Vehicles.manufacture_year),
                                           price_amount      = COALESCE(EXCLUDED.price_amount, Vehicles.price_amount),
                                           price_currency    = COALESCE(EXCLUDED.price_currency, Vehicles.price_currency),
                                           model_id          = COALESCE(EXCLUDED.model_id, Vehicles.model_id);