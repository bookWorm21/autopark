-- 1. Виды транспорта
INSERT INTO VehicleKind (kind_name, description) VALUES
                                                     ('Легковой', 'Легковые автомобили'),
                                                     ('Грузовой', 'Грузовые автомобили'),
                                                     ('Автобус', 'Автобусы для перевозки пассажиров');

-- 2. Модели автомобилей
INSERT INTO VehicleModels (
    brand_name, model_name, vehicle_kind_id,
    fuel_tank_capacity, length_mm, width_mm, height_mm,
    payload_capacity_kg, passenger_capacity
) VALUES
      ('Toyota', 'Camry', 1, 60, 4885, 1840, 1455, 500, 5),
      ('ГАЗ', 'ГАЗель NEXT', 2, 85, 5630, 2068, 2440, 1500, 3),
      ('Mercedes', 'Sprinter', 3, 75, 5932, 1993, 2640, 1500, 16);

-- 3. Предприятия (3 штуки с разными сценариями)
INSERT INTO Enterprises (name, email, website) VALUES
                                                   ('ТрансЛогистик', 'info@translogistic.ru', 'translogistic.ru'),        -- ID 1: будет с авто и водителями
                                                   ('ГрузоПеревозки', 'contact@gp.ru', 'gruzoperevozki.ru'),           -- ID 2: будет с авто, без водителей
                                                   ('АвтоПарк', 'admin@autopark.ru', 'autopark.ru');                    -- ID 3: пустое (без авто и водителей)

-- 4. Автомобили
-- Предприятие 1 (ТрансЛогистик): 2 автомобиля
INSERT INTO Vehicles (
    model_id, enterprise_id, price_amount, price_currency,
    manufacture_year, mileage, country_of_origin, vehicle_number
) VALUES
      (1, 1, 3500000, 'RUB', 2022, 15000, 'Япония', 'А111АА777'),
      (2, 1, 2200000, 'RUB', 2021, 45000, 'Россия', 'В222ВВ777');

-- Предприятие 2 (ГрузоПеревозки): 1 автомобиль
INSERT INTO Vehicles (
    model_id, enterprise_id, price_amount, price_currency,
    manufacture_year, mileage, country_of_origin, vehicle_number
) VALUES
    (3, 2, 5500000, 'RUB', 2023, 5000, 'Германия', 'С333СС777');

-- Предприятие 3 (АвтоПарк): без автомобилей (ничего не вставляем)

-- Автомобиль без предприятия (для теста)
INSERT INTO Vehicles (
    model_id, enterprise_id, price_amount, price_currency,
    manufacture_year, mileage, country_of_origin, vehicle_number
) VALUES
    (1, NULL, 2800000, 'RUB', 2020, 80000, 'Япония', 'Д444ДД777');

-- 5. Водители
-- Предприятие 1 (ТрансЛогистик): 2 водителя
INSERT INTO Drivers (
    surname, first_name, year_of_birth, salary, salary_currency, enterprise_id
) VALUES
      ('Иванов', 'Иван', 1985, 80000, 'RUB', 1),
      ('Петров', 'Петр', 1990, 75000, 'RUB', 1),
      ('Сидоров', 'Сергей', 1988, 90000, 'RUB', 2);

-- Предприятие 2 (ГрузоПеревозки): без водителей (ничего не вставляем)

-- Предприятие 3 (АвтоПарк): без водителей (ничего не вставляем)

-- 6. Связи водителей с автомобилями (DriverVehicles)
-- Водитель 1 (Иванов) -> Автомобиль 1 (Toyota Camry предприятия 1)
INSERT INTO DriverVehicles (driver_id, vehicle_id, active) VALUES
    (1, 1, true);

-- Водитель 2 (Петров) -> Автомобиль 2 (ГАЗель предприятия 1)
INSERT INTO DriverVehicles (driver_id, vehicle_id, active) VALUES
    (2, 2, true);

-- Водитель 3 (Сидоров без предприятия) -> Автомобиль 4 (без предприятия)
INSERT INTO DriverVehicles (driver_id, vehicle_id, active) VALUES
    (3, 4, false);

INSERT INTO Users(keycloak_id) VALUES
                                ('5520f1fb-698e-48fa-b720-17207281d59f'),
                                ('09019213-c32c-42fe-8a08-978a3c172431');

INSERT INTO managers (user_id, surname, first_name) values
                                               (1, 'Подольский', 'Порфирий'),
                                               (2, 'Разумихин', 'Дмитрий');

INSERT INTO managerenterprises (manager_id, enterprise_id) values
                                                               (1, 1),
                                                               (1, 2),
                                                               (2, 2),
                                                               (2, 3);