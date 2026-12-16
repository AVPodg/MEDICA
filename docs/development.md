# Локальная разработка MEDICA

Все команды Docker Compose выполняются из корня репозитория.

Для запуска Go API вне контейнера выполните `go run ./cmd/api` из каталога `api/` с параметрами подключения `PG*`. SQL отчётов читается из `../db/reports`. При запуске из другой рабочей папки задайте `MEDICA_REPORTS_DIR`.

## Запуск API

1. Скопируйте `.env.example` в `.env`. Задайте разные пароли для `DB_ADMIN_PASSWORD`, `DB_MIGRATION_PASSWORD` и `DB_APP_PASSWORD`. Администратор, процесс миграций и API используют отдельные роли.
2. Выполните `docker compose up -d --build`. При первом запуске с пустым томом PostgreSQL создаёт роли. Сервис `migrate` дожидается готовности БД и применяет миграции. После его успешного завершения запускается API.
3. Откройте [проверку готовности](http://localhost:8000/health). Если PostgreSQL отвечает на `PingContext` под прикладной ролью, API возвращает HTTP 200 и `{"status":"ready"}`.

Если том создан ранее, сохраните настройки существующей базы и её ролей, заполните новые переменные в `.env` и выполните `docker compose up -d db`. Для тома из задачи 102 один раз создайте роль миграций:

```sh
docker compose exec db sh -c 'psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -f /docker-entrypoint-initdb.d/20-create-migration-role.sql'
```

Для тома, созданного до задачи 102, дополнительно создайте прикладную роль:

```sh
docker compose exec db sh -c 'psql -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB" -f /docker-entrypoint-initdb.d/10-create-app-role.sql'
```

Затем выполните `docker compose up -d --build`.

## Миграции

Помещайте файлы в каталог `db/migrations/` в формате `000001_описание.up.sql`. Номер уникален и задаёт числовой порядок. Файлы `*.down.sql` пропускаются. Для уже применённой версии создавайте исправление следующим номером.

Каждый файл и запись о его версии в `schema_migrations` фиксируются одной транзакцией. Можно использовать внешнюю пару `BEGIN;` и `COMMIT;` в начале и конце файла. Ошибка откатывает текущий файл, предыдущие версии сохраняются. После исправления выполните `docker compose run --rm migrate`. Команда также подходит для применения новых файлов к работающей БД. Параллельные запуски по очереди получают блокировку PostgreSQL.

Две тестовые миграции находятся в `api/cmd/migrate/testdata/`. Автоматическая проверка применяет их в тестовом сеансе PostgreSQL и проверяет повторный запуск и восстановление после ошибки. Из каталога `api/` запустите `go test ./...`. Для проверки с БД дополнительно задайте `MEDICA_TEST_POSTGRES=1` и параметры подключения `PGHOST`, `PGPORT`, `PGDATABASE`, `PGUSER`, `PGPASSWORD` и `PGSSLMODE`, затем выполните `go test -count=1 -v ./cmd/migrate`.

## Проверка восстановления

Выполните `docker compose stop db` и снова откройте `/health`. Ожидаемый результат — HTTP 503 и `{"status":"unavailable"}`. Выполните `docker compose start db`. После готовности PostgreSQL тот же запрос снова вернёт HTTP 200 без перезапуска API.
