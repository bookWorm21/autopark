LOCAL_ENV=./config/local.env

.PHONY: up
up-environment:
	docker-compose --env-file $(LOCAL_ENV) -f ./docker-compose.yaml up -d

.PHONY: down
down-environment:
	docker-compose --env-file $(LOCAL_ENV) -f ./docker-compose.yaml down

.PHONY: clean-local-data
clean-local-data:
	docker volume rm autopark_pg_data_cars

.PHONY: generate-sql
generate-sql:
	sqlc generate --file ./db/sqlc.yaml


# TODO: format and save commands
# Запуска с специальным профилем (go приложение тоже будет в контейнере)
# docker-compose --profile app up -d --build

