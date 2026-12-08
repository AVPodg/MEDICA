# MEDICA — 03. Регистрация и запись

Часть 03 реализует регистрацию пациента, запись к врачу, перенос и отмену приёма в PostgreSQL. Из клиентского кода операции вызываются через `SELECT`. HTTP-маршруты относятся к этапу интеграции с Go API.

## Операции и миграции

| Задача | Вызов | Результат |
|---|---|---|
| 03.1 · [миграция 003](migrations/000003_book_appointment.up.sql) | `book(patient_id, doctor_id, scheduled_at, duration_minutes, complaint)` | Создаёт приём со статусом `scheduled` для существующего пациента и возвращает ID приёма. |
| 03.2 · [миграция 004](migrations/000004_register_and_book.up.sql) | `register_and_book(medical_record_number, full_name, birth_date, phone, doctor_id, scheduled_at, duration_minutes, complaint)` | Создаёт пациента, вызывает `book` и возвращает одну строку с `patient_id` и `appointment_id`. |
| 03.3 · [миграция 005](migrations/000005_manage_appointment.up.sql) | `reschedule(appointment_id, scheduled_at, duration_minutes)` | Меняет время и длительность запланированного приёма у того же врача и возвращает прежний ID. |
| 03.3 · миграция 005 | `cancel(appointment_id)` | Сохраняет приём, меняет статус на `cancelled`, освобождает слот и возвращает прежний ID. |

Время передавайте как `timestamptz` с явным смещением, например `2030-01-15T10:00:00+03:00`. Идентификаторы имеют тип `bigint`, длительность — целое число минут от 10 до 240. Телефон и жалоба могут быть `NULL`.

## Правила и ошибки

- Триггер `appointment_check_doctor_active` проверяет `doctor.is_active` при записи и переносе. На время проверки он берёт `FOR SHARE` на строку врача. Отмена доступна и после отключения врача.
- Запланированные и завершённые приёмы занимают интервал `[начало, конец)`. Ограничения из миграции 002 отдельно проверяют пересечения у врача и пациента. Приём может начинаться ровно в момент окончания предыдущего.
- `register_and_book` выполняет обе вставки в одной транзакции. При занятом слоте или повторном номере медкарты ни пациент, ни приём из этого вызова не сохраняются.
- `reschedule` и `cancel` изменяют только строки со статусом `scheduled`. При конфликте переноса исходная строка остаётся прежней. Повторная отмена и перенос завершённого приёма отклоняются.

## Запуск проверки

Для проверки нужны миграции `001–005`. Создайте локальный `.env` по [шаблону](.env.example), если его ещё нет. Задайте `DB_ADMIN_PASSWORD`, `DB_MIGRATION_PASSWORD` и `DB_APP_PASSWORD`. Запустите отдельный Compose-проект, чтобы использовать отдельный том PostgreSQL.

```powershell
docker compose -p medica-part03 up -d --wait db
docker compose -p medica-part03 run --rm --build --no-deps migrate
docker compose -p medica-part03 exec db psql -U medica_migrator -d medica
```

В последней команде подставьте свои `DB_MIGRATION_USER` и `DB_NAME`, если они изменены. Пример выполняется под владельцем таблиц. Для подключения этих функций к API отдельно настраиваются права прикладной роли: текущая роль `medica_app` получает только подключение к БД.

## Откат миграций

Файлы [005 down](migrations/000005_manage_appointment.down.sql), [004 down](migrations/000004_register_and_book.down.sql) и [003 down](migrations/000003_book_appointment.down.sql) удаляют функции и триггер в обратном порядке. Записи пациентов и приёмов сохраняются. Штатный мигратор применяет только `*.up.sql`. Ручной запуск `down` используйте в тестовой БД: он меняет схему, а запись о версии в `schema_migrations` остаётся.
