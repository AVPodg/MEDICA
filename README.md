# MEDICA

## Запуск API

1. Скопируйте `.env.example` в `.env`. Задайте разные пароли для `DB_ADMIN_PASSWORD` и `DB_APP_PASSWORD`. Для приложения используйте отдельное имя роли (по умолчанию `medica_app`).
2. Выполните `docker compose up -d --build`. PostgreSQL создаёт прикладную роль при первом запуске с пустым томом.
3. Откройте [проверку готовности](http://localhost:8000/health). Если PostgreSQL отвечает на `PingContext` под прикладной ролью, API возвращает HTTP 200 и `{"status":"ready"}`.

Если том создан до добавления API, сохраните прежние настройки администратора и базы. После запуска обновлённого Compose один раз создайте новую прикладную роль в существующей базе:

```sh
docker compose exec db sh -c 'psql -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB" -f /docker-entrypoint-initdb.d/10-create-app-role.sql'
```

## Проверка восстановления

Выполните `docker compose stop db` и снова откройте `/health`. Ожидаемый результат — HTTP 503 и `{"status":"unavailable"}`. Выполните `docker compose start db`. После готовности PostgreSQL тот же запрос снова вернёт HTTP 200 без перезапуска API.
