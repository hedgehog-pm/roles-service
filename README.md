# roles-service

Сервис управления ролями, шаблонами ролей, назначениями пользователей и
каталогом прав для system/workspace/project.

Основной сценарий — CRUD ролей, назначение пользователю по `user_id` и отзыв
назначения. Также реализован CRUD шаблонов — заготовок имени и набора прав
для создания роли. Списки назначений по роли, пользователю и scope пока имеют
черновой контракт для фронтенда, поскольку users-service ещё не готов.
Они возвращают назначения без профилей пользователей. Подробности —
в [руководстве фронтенда](docs/guides/frontend.md#черновые-списки-назначений).

## Локальный запуск

Нужны Go 1.27 или новее и запущенный Docker Desktop с Docker Compose v2,
поддерживающим `up --wait`. Compose запускает PostgreSQL, backend работает
локально через Go. Выполните из корня проекта в PowerShell:

```powershell
$env:ROLES_DATABASE_PASSWORD = "roles_local"
docker compose up -d --wait roles-db
if ($LASTEXITCODE -ne 0) { throw "PostgreSQL did not become ready" }

$env:DATABASE_URL = "postgres://roles_service:roles_local@127.0.0.1:55432/roles_service?sslmode=disable"
$env:HTTP_ADDR = "127.0.0.1:8080"

go run ./cmd/migrate
if ($LASTEXITCODE -ne 0) { throw "Database migration failed" }
go run ./cmd/service
```

Пока сервис аутентификации не готов, подключена middleware `DevelopmentActor`.
Все операции выполняются от пользователя с ID `1`, Bearer-токен не требуется
и не проверяется. Переменная `DEV_ACTOR_ID` не используется.
Middleware `Authentication` подготовлена для подключения проверки токена,
но сейчас не включена. Миграции выполняйте отдельно перед запуском сервиса.

`--wait` ждёт успешного healthcheck PostgreSQL перед миграциями. Пароль
`roles_local` предназначен для локального примера. При уже созданном томе
используйте пароль, с которым БД была инициализирована: изменение переменной
не меняет пароль существующего пользователя PostgreSQL.


## Документация

Для подключения фронтенда используйте:

- [Быстрый старт API](docs/quick-start.md).
- [Маршруты, формы, списки и ошибки](docs/guides/frontend.md).
- [Ограничения аутентификации, CORS и AuthZ](docs/limitations.md).
- [Устройство сервиса и тесты](docs/role-module.md).

Текущий [OpenAPI-контракт](api/server/roles/openapi.yaml) можно импортировать
в Postman.

Для сайта документации нужны Python и make: `make docs` запускает локальный
просмотр, `make docs-build` выполняет строгую сборку. Зависимости устанавливаются
из `requirements-docs.txt` в `.venv-docs`. После удаления или переноса Python
это виртуальное окружение нужно пересоздать.

## Проверки в PowerShell без make

Запускайте из корня репозитория. Команды соответствуют целям Makefile:

~~~powershell
go tool golangci-lint fmt
go tool golangci-lint config verify
go tool golangci-lint run
go build ./cmd/...
go test ./...
~~~

`go test -count=1 -v ./internal/api`.
