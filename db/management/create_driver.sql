WITH admin_input AS (
    SELECT
        -- === ИДЕНТИФИКАТОРЫ (Обязательны) ===
        'Иванов'::varchar(30)  AS surname,
        'Иван'::varchar(30)    AS first_name,
        1985::smallint         AS year_of_birth,

        -- === ДАННЫЕ (NULL = не менять) ===
        NULL::bigint AS salary,
        NULL::bigint AS salary_currency,

        -- === ПРЕДПРИЯТИЕ (Обязательно при создании нового водителя) ===
        'ООО ТрансЛогистик'::varchar(30) AS enterprise_name
)
-- ==========================================
INSERT INTO Drivers (surname, first_name, year_of_birth, salary, salary_currency, enterprise_id)
SELECT
    i.surname, i.first_name, i.year_of_birth,
    i.salary, i.salary_currency, e.enterprise_id
FROM admin_input i
-- INNER JOIN: если предприятие не указано или не найдено — запрос вернет 0 строк
         JOIN Enterprises e ON e.name = i.enterprise_name

    ON CONFLICT (surname, first_name, year_of_birth) DO UPDATE SET
    salary          = COALESCE(EXCLUDED.salary,          Drivers.salary),
                                                            salary_currency = COALESCE(EXCLUDED.salary_currency, Drivers.salary_currency),
                                                            enterprise_id   = COALESCE(EXCLUDED.enterprise_id,   Drivers.enterprise_id);