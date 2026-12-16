# Подготовка данных и интеграционные тесты

Вся подготовка CSV и загрузка партии находится в файлах `*_test.go`. Юнит-тесты генератора находятся в `generate_test.go`, проверки транзакций PostgreSQL — в `integration_test.go`.

Из корня проекта запустите собственное окружение этого пакета:

```powershell
docker compose -f api/tests/data/compose.yml up --build --abort-on-container-exit --exit-code-from test
docker compose -f api/tests/data/compose.yml down
```

PostgreSQL работает во внутренней сети Compose, без опубликованных портов. Данные находятся в tmpfs. Доверенное подключение включено только в этом изолированном тестовом окружении.

Для ручной подготовки данных из каталога `api/`:

```powershell
go test -count=1 -v ./tests/data -run '^TestDataCommand$' -args generate -out ./tests/data/generated/demo -count 1000 -seed 42
go test -count=1 -v ./tests/data -run '^TestDataCommand$' -args check -dir ./tests/data/generated/demo
```

Для `load` задайте параметры `PG*` отдельной базы с применёнными миграциями. Через сервис `data` в корневом `compose.tools.yml` доступны те же команды `generate`, `check`, `load`.

Общий `go test ./...` пропускает ручную команду при отсутствии аргументов. Тесты транзакций включаются через `MEDICA_TEST_POSTGRES=1` и создают собственную схему PostgreSQL с очисткой после проверки.
