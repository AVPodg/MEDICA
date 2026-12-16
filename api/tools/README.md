# Инструменты

| Команда из каталога api | Назначение | Реализация |
| --- | --- | --- |
| `go run ./tools/migrate` | Применить версии схемы | [migrate/internal/runner](migrate/internal/runner) |
| `go run ./tools/history` | Перенести историю ЛР2 | [history/internal/runner](history/internal/runner) |
| `go run ./tools/benchmark` | Измерить запросы до и после индексов | [benchmark/internal/runner](benchmark/internal/runner) |

В каталоге каждой команды один `main.go`. Он запускает реализацию и сообщает об ошибке. Проверки реализации находятся в соседних `*_test.go`.

Подготовка тестовых данных находится в [tests/data](../tests/data), вместе с собственным окружением PostgreSQL.

## SQL

| Работа | SQL и место выполнения |
| --- | --- |
| Запросы пользовательских отчётов | [db/reports](../../db/reports), выполнение через [repository отчётов](../internal/repository/reports_postgres.go) |
| CRUD пациентов | [SQL пациентов](../internal/repository/sql/patients), [выполнение](../internal/repository/patients_postgres.go) |
| Запись и перенос приёма | [SQL приёмов](../internal/repository/sql/appointments), [выполнение](../internal/repository/appointments_postgres.go) |
| Закрытие визита | [SQL закрытия](../internal/repository/sql/clinical), [выполнение](../internal/repository/clinical_postgres.go) |
| Планы EXPLAIN и пробная вставка | [SQL замеров](benchmark/internal/runner/sql), [scenarios.go](benchmark/internal/runner/scenarios.go), [measure.go](benchmark/internal/runner/measure.go) |
| Загрузка тестовой партии | [SQL загрузки](../tests/data/sql), [выполнение](../tests/data/import_helpers_test.go) |
| Перенос старой схемы | [Изменение схемы](history/sql), [служебные запросы](history/internal/runner/sql) |
| Исполнитель миграций | [SQL мигратора](migrate/internal/runner/sql) |
| Схема, функции и триггеры | [db/migrations](../../db/migrations) |

Запуск ручных инструментов через Docker описан в [инструкции этапа 09](../../docs/stage09/README.md).
