---
title: Быстрый старт
description: Выбрать системное право, создать роль, назначить её пользователю и проверить результат.
---

# Создать первую роль

Создайте роль «Создатель рабочих пространств» и назначьте её пользователю
с ID `8`. Для [системной роли](concepts.md#scope) не понадобится
создавать рабочее пространство или вступать в проект.

В примерах запущенный сервис доступен по адресу `http://localhost:8080`.
Для запросов нужен `curl` с поддержкой `--json`.
Если вы работаете на общем стенде, используйте ID тестового пользователя.

## Выберите право

```sh title="GET /permissions"
curl 'http://localhost:8080/permissions?scope_type=system'
```

В ответе найдите «Создание рабочих пространств». Для создания роли
возьмите значение поля `code` этого права — `system.workspace.create`.

## Создайте роль {#create-role}

Передайте имя и массив кодов прав. Путь `/system/roles` уже задаёт уровень,
поэтому поля `system_id` и `scope_type` в запросе отсутствуют.

```sh title="POST /system/roles"
curl http://localhost:8080/system/roles --json '{
  "name": "Создатель рабочих пространств",
  "permission_codes": ["system.workspace.create"]
}'
```

Сервис вернёт `201 Created` и созданную роль.
В массиве `permissions` у каждого права есть название, описание и группа.

```json title="Пример ответа · 201 Created"
{
  "id": 1,
  "name": "Создатель рабочих пространств",
  "permissions": [
    {
      "code": "system.workspace.create",
      "title": "Создание рабочих пространств",
      "description": "Разрешает создавать рабочие пространства в системе.",
      "group": "workspaces"
    }
  ],
  "version": 1,
  "created_by": 1,
  "created_at": "2026-12-12T15:11:17.193552+07:00",
  "updated_at": "2026-12-12T15:11:17.193552+07:00"
}
```

Сохраните `id` роли. Дальше в примерах используется `1`.
Если вы получили другой ID, подставьте его в путь сразу после `/roles/`.

## Назначьте роль пользователю {#assign}

Укажите ID роли и пользователя в пути. Тело запроса не требуется.

```sh title="PUT /system/roles/1/assignments/8"
curl -X PUT http://localhost:8080/system/roles/1/assignments/8
```

```json title="Пример ответа · 201 Created"
{
  "role_id": 1,
  "user_id": 8,
  "target_type": "system",
  "target_id": 1,
  "assigned_by": 1,
  "assigned_at": "2026-12-12T15:11:17.211356+07:00"
}
```

В ответе `role_id` обозначает созданную роль, а `target_id` — единую систему.
Повторите запрос. Сервис вернёт `200 OK` с тем же временем назначения.

## Проверьте результат

```sh title="GET /system/roles/1/assignments"
curl http://localhost:8080/system/roles/1/assignments
```

Найдите в `items` запись с `user_id: 8`. Если роль только что создали
и назначили одному пользователю, в поле `total` будет `1`.

!!! note "Что подтверждает проверка"
    Сервис сохранил назначение. Проверка разрешённых пользователю действий
    [пока недоступна](limitations.md#permissions).

## Отзовите назначение

```sh title="DELETE /system/roles/1/assignments/8"
curl -i -X DELETE http://localhost:8080/system/roles/1/assignments/8
```

Сервис ответит `204 No Content`. Снова запросите список назначений.
Если других пользователей у роли нет, список будет пустым.

```json title="Пример ответа · 200 OK"
{
  "items": [],
  "total": 0,
  "limit": 20,
  "offset": 0
}
```

Сама роль сохранилась. Её можно выдать другому пользователю
или [удалить](guides/roles.md#delete-role).

Дальше попробуйте [создать проектную роль](guides/roles.md#create-role)
и [назначить её в двух проектах](guides/assignments.md#assign).
