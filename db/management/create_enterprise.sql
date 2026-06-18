WITH admin_input AS (
    SELECT
        -- === ИДЕНТИФИКАТОР (Обязателен) ===
        'ООО ТрансЛогистик'::varchar(30) AS name,

        -- === ДАННЫЕ (NULL = не менять) ===
        NULL::varchar(30) AS email,
        NULL::varchar(30) AS website
)
-- ==========================================
INSERT INTO Enterprises (name, email, website)
SELECT i.name, i.email, i.website
FROM admin_input i

    ON CONFLICT (name) DO UPDATE SET
    email   = COALESCE(EXCLUDED.email,   Enterprises.email),
                              website = COALESCE(EXCLUDED.website, Enterprises.website);
