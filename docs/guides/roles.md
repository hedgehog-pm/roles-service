# Роли и шаблоны

## Выбор уровня {#catalog}

Для списка ролей используйте `GET`, для создания — `POST` по тому же пути.

| Уровень | Каталог ролей | Где действует назначение |
| --- | --- | --- |
| `system` | `/system/roles` | Во всей системе |
| `workspace` | `/workspaces/7/roles` | В рабочем пространстве 7 |
| `project` | `/workspaces/7/project-roles` | В выбранном проекте пространства 7 |

Проектную роль создают один раз в рабочем пространстве и
[назначают отдельно в каждом проекте](assignments.md#assign).

## Права {#permissions}

В `scope_type` укажите уровень из таблицы. Из ответа возьмите значения `code`.

```sh
curl 'http://localhost:8080/permissions?scope_type=project'
```

## Создание роли {#create-role}

Укажите имя от 1 до 200 символов и хотя бы один код права. Все коды должны
относиться к одному уровню и не повторяться.

```sh
curl http://localhost:8080/workspaces/7/project-roles --json '{
  "name": "Тестировщик",
  "permission_codes": ["project.issue.view", "project.issue.create"]
}'
```

Сохраните `id` для назначения и `version` для изменений. В примерах ID роли равен `17`.

## Шаблоны {#templates}

Шаблон удобно использовать в нескольких рабочих пространствах.
Чтобы сохранить его, отправьте в `POST /role-templates` те же `name` и `permission_codes`,
добавив `"target_scope_type": "project"`.

Чтобы создать роль по шаблону, выберите его из `GET /role-templates?target_scope_type=project`.
Скопируйте `name` и перенесите коды из `permissions[].code` в `permission_codes`.
Изменение или удаление шаблона не затронет созданные роли.

![Из одного шаблона создают роль и назначают её в двух проектах](../assets/data-model.svg)

## Поиск {#find-role}

Параметр `search` ищет роли и шаблоны по части имени. Для ролей есть фильтр
по коду права `permission_code`. По умолчанию на странице 20 записей.
Для второй страницы добавьте `limit=20&offset=20`.

## Изменение {#update-role}

Запросите `GET /workspaces/7/project-roles/17` и передайте `version` из ответа в `expected_version`.
Запрос `PUT` заменяет имя и весь набор прав для всех назначений этой роли.

```sh
curl -X PUT http://localhost:8080/workspaces/7/project-roles/17 --json '{
  "name": "Тестировщик",
  "permission_codes": ["project.issue.view", "project.issue.create", "project.board.view"],
  "expected_version": 1
}'
```

Шаблоны обновляются так же по пути `/role-templates/{id}`.
Уровень роли или шаблона изменить нельзя.

## Удаление {#delete-role}

**Удаление роли снимает все её назначения.** Чтобы снять роль у одного человека,
[отзовите назначение](assignments.md#revoke).

Для удаления укажите актуальную версию в URL, например
`DELETE /workspaces/7/project-roles/17?expected_version=2`.
