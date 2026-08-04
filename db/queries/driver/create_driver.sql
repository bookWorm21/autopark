-- name: CreateDriver :one
INSERT INTO Drivers (surname, first_name, year_of_birth, salary, salary_currency, enterprise_id)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (surname, first_name, year_of_birth) DO UPDATE SET
    salary          = EXCLUDED.salary,
    salary_currency = EXCLUDED.salary_currency,
    enterprise_id   = EXCLUDED.enterprise_id
RETURNING driver_id;