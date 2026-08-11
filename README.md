#### Полезные команды

##### Запросы данных

###### Получение токена

```bash
TOKEN=$(curl -s -X POST "http://localhost:8080/realms/autopark_realm/protocol/openid-connect/token" \
-d "grant_type=password" \
-d "client_id=autopark_api" \
-d "username=manager_2" \
-d "password=password" | jq -r '.access_token')
```

##### Предприятия

###### Предприятия: получение списка
```bash
curl -s -X GET "http://localhost:3000/enterprises" \
  -H "Authorization: Bearer $TOKEN" | jq
```

###### Предприятия: создание

```bash
curl -s -X POST "http://localhost:3000/enterprises" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "НовоеПредприятие",
    "email": "info@new-enterprise.ru",
    "website": "new-enterprise.ru"
  }' | jq
```

###### Предприятия: получение по ID

```bash
curl -s -X GET "http://localhost:3000/enterprises/1" \
  -H "Authorization: Bearer $TOKEN" | jq
```

###### Предприятия: обновление

```bash
curl -s -X PUT "http://localhost:3000/enterprises/1" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "ТрансЛогистик-Обновленный",
    "email": "new@translogistic.ru",
    "website": "new.translogistic.ru"
  }' | jq
```

###### Предприятия: удаление

```bash
curl -s -X DELETE "http://localhost:3000/enterprises/3" \
  -H "Authorization: Bearer $TOKEN" -w "\nHTTP Status: %{http_code}\n"
```

###### Предприятия: пагинация с курсором

Первая страница (limit=10 по умолчанию, можно указать явно):

```bash
curl -s -X GET "http://localhost:3000/enterprises?limit=10" \
  -H "Authorization: Bearer $TOKEN" | jq
```

В ответе придут предприятия и `next_cursor` — base64 от `{"last_seen_id":<id>,"limit":10}`. Для получения следующей страницы передайте `next_cursor` в параметр `cursor`:

```bash
NEXT_CURSOR=$(curl -s -X GET "http://localhost:3000/enterprises?limit=10" \
  -H "Authorization: Bearer $TOKEN" | jq -r '.next_cursor')

curl -s -X GET "http://localhost:3000/enterprises?cursor=$NEXT_CURSOR" \
  -H "Authorization: Bearer $TOKEN" | jq
```

##### Водители

###### Водители: получение списка
```bash
curl -s -X GET "http://localhost:3000/drivers" \
  -H "Authorization: Bearer $TOKEN" | jq
```

##### Автомобили

###### Автомобили: получение списка
```bash
curl -s -X GET "http://localhost:3000/vehicles" \
  -H "Authorization: Bearer $TOKEN" | jq
```

###### Автомобили: создание

```bash
curl -s -X POST "http://localhost:3000/vehicles" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "vehicle_number": "Е444ЕЕ777",
    "country_of_origin": "Россия",
    "mileage": 10000,
    "manufacture_year": 2024,
    "price_amount": 4200000,
    "price_currency": "RUB",
    "model_id": 2,
    "enterprise_id": 1
  }' | jq
```

###### Автомобили: получение по ID

```bash
curl -s -X GET "http://localhost:3000/vehicles/1" \
  -H "Authorization: Bearer $TOKEN" | jq
```

###### Автомобили: обновление

```bash
curl -s -X PUT "http://localhost:3000/vehicles/1" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "mileage": 20000,
    "price_amount": 3100000
  }' | jq
```

###### Автомобили: удаление

```bash
curl -s -X DELETE "http://localhost:3000/vehicles/4" \
  -H "Authorization: Bearer $TOKEN" -w "\nHTTP Status: %{http_code}\n"
```

###### Автомобили: пагинация с курсором

Первая страница (limit=10 по умолчанию, можно указать явно):

```bash
curl -s -X GET "http://localhost:3000/vehicles?limit=10" \
  -H "Authorization: Bearer $TOKEN" | jq
```

В ответе придут автомобили и `next_cursor` — base64 от `{"last_seen_id":<id>,"limit":10}`. Для получения следующей страницы передайте `next_cursor` в параметр `cursor`:

```bash
NEXT_CURSOR=$(curl -s -X GET "http://localhost:3000/vehicles?limit=10" \
  -H "Authorization: Bearer $TOKEN" | jq -r '.next_cursor')

curl -s -X GET "http://localhost:3000/vehicles?cursor=$NEXT_CURSOR" \
  -H "Authorization: Bearer $TOKEN" | jq
```

#### Модели автомобилей

```bash
curl -s -X GET "http://localhost:3000/vehicles_models" \
  -H "Authorization: Bearer $TOKEN" | jq
```

#### Генератор тестовых данных

```bash
# Генерация предприятия с 100 машинами (каждая 10-я — с водителем)
go run ./cmd/enterprise-generator/ -vehicles 100

# Добавление 50 машин к уже существующему предприятию с ID=5
go run ./cmd/enterprise-generator/ -vehicles 50 -enterprise-id 5

# Можно указать путь к конфигу
go run ./cmd/enterprise-generator/ -vehicles 50 -config config/local.yaml
```

Скрипт **enterprise-generator** создаёт:
- одно случайное предприятие с уникальным названием (если не указан `-enterprise-id`);
- заданное количество машин со случайными характеристиками (модель, пробег, цена, страна, госномер);
- примерно для каждой 10-й машины — водителя и привязку к ней (таблица `DriverVehicles`).

**Параметры:**
- `-vehicles` — количество создаваемых машин (по умолчанию 100);
- `-enterprise-id` — ID существующего предприятия, к которому добавлять машины (если не указан, создаётся новое предприятие);
- `-manager-id` — ID менеджера, которому принадлежат создаваемые сущности (по умолчанию 1);
- `-config` — путь к файлу конфигурации.

##### Управление инфраструктурой

###### Миграции в локальной базе
```bash
goose -dir ./db/migrations postgres "postgresql://user:password@127.0.0.1:5432/cars_db?sslmode=disable" up
```