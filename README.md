# roles-service

HTTP API для управления ролями, шаблонами и назначениями в системе, рабочих пространствах и проектах.

## Локальный запуск

Нужны Go 1.27.4 или новее и PostgreSQL. Укажите строку подключения в `DATABASE_URL`.
Из корня проекта примените миграции и запустите сервис.

```sh
make migrate
go run ./cmd/service
```

По умолчанию API доступен на `http://localhost:8080`. В режиме разработки
сервис выполняет запросы от имени пользователя `1` без проверки токена и прав.

[Первый запрос](docs/index.md) · [OpenAPI](api/server/openapi.yaml) · [Ошибки и ограничения](docs/limitations.md)

Для просмотра документации и Swagger запустите `make docs` (нужен Python 3)
и откройте [localhost:8000](http://127.0.0.1:8000).

## SpiceDB

Без подключения к SpiceDB сервис накапливает события в PostgreSQL.
Чтобы включить синхронизацию, перед запуском задайте `SPICEDB_ENDPOINT`
(например, `localhost:50051`) и `SPICEDB_TOKEN`. Для локального сервера
без TLS добавьте `SPICEDB_INSECURE=true`.

Используйте схему `authz-contracts@32c5af9` с типами `role/projectrole` и
`role/projectassignment`. Сервис отправляет изменения ролей и назначений
начиная с миграции `008_spicedb_outbox.sql`. Шаблоны и прежние события пропускает.

При сбое сервис повторяет отправку. Запрос покажет, сколько событий осталось в очереди.

```sql
SELECT count(*) FROM outbox_messages
WHERE spicedb_batch IS NOT NULL AND spicedb_delivered_at IS NULL;
```
