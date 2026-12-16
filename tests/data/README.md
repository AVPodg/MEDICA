# Генерация и загрузка CSV

Из корня репозитория запустите обычную команду Go. Для проверки контейнером нужны Docker Compose и заполненный файл `.env`.

```sh
go -C tests run ./data generate -out data/generated/demo -count 1000 -seed 42
go -C tests run ./data check -dir data/generated/demo
docker compose -f compose.yml -f compose.tools.yml run --build --rm --no-deps data check -dir /data/generated/demo
```

Каталогу `tests/data/generated/` на хосте соответствует `/data/generated/` в контейнере. Для повторной генерации выберите новый каталог. Формат и атомарная загрузка описаны в [инструкции](../../docs/test-data.md).

Для проверки отката достаточно временного PostgreSQL без публикации порта. Всегда завершайте проверку командой down с тем же именем проекта.

```sh
docker compose -p medica-data-tests -f tests/data/compose.yml up --build --abort-on-container-exit --exit-code-from test
docker compose -p medica-data-tests -f tests/data/compose.yml down
```

Большой тест запускается явно. В PowerShell выполните `$env:MEDICA_TEST_LARGE='1'`, затем `go -C tests test -count=1 -run '^TestLargeGeneratedDataset$' ./data`. После проверки выполните `Remove-Item Env:MEDICA_TEST_LARGE`.
