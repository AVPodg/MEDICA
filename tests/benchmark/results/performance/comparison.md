# Измерения этапа 09.3

База `medica_stage09_load`, приёмов 100000, завершённых 60000, пациентов 2000, назначений 30000.

PostgreSQL: PostgreSQL 17.11 (Debian 17.11-1.pgdg13+2) on x86_64-pc-linux-gnu, compiled by gcc (Debian 14.2.0-19) 14.2.0, 64-bit. Shared buffers: 128MB, work_mem: 4MB.

Один прогрев и пять запусков каждого запроса в каждой фазе. В таблице — медиана времени выполнения и буферы соответствующего запуска. Кеш прогрет; сервер и ОС не перезапускались.

| Запрос | До, мс | После, мс | Hit/read до | Hit/read после | Результат совпал |
| --- | ---: | ---: | --- | --- | --- |
| doctor-schedule | 11.051 | 0.348 | 2428/0 | 41/0 | да, SHA-256 |
| weekly-workload | 0.236 | 0.020 | 47/0 | 3/0 | да, SHA-256 |
| monthly-diagnoses | 28.387 | 2.634 | 5930/0 | 3548/0 | да, SHA-256 |
| insert-100-appointments | 24.731 | 23.541 | 2536/0 | 2842/0 | запись откатывается |

Размеры новых индексов: расписание — 4128768 байт, завершённые приёмы — 2457600 байт, недельная сводка — 139264 байт.

## doctor-schedule

До: Seq Scan.

После: Bitmap Heap Scan; Bitmap Index Scan appointment_doctor_period_idx; Seq Scan.

## weekly-workload

До: Seq Scan.

После: Bitmap Heap Scan; Bitmap Index Scan weekly_workload_specialty_period_idx.

## monthly-diagnoses

До: CTE Scan; Function Scan; Index Scan appointment_one_primary_diagnosis_uk; Seq Scan; Subquery Scan.

После: CTE Scan; Function Scan; Index Only Scan appointment_completed_period_idx; Index Scan appointment_one_primary_diagnosis_uk; Seq Scan; Subquery Scan.

## insert-100-appointments

До: Function Scan.

После: Function Scan.

SQL, параметры, контрольные суммы и условия сохранены в summary.json. Полные планы пяти запусков — в before/ и after/. Экспериментальные индексы и пробные вставки отменены; исходное состояние индексов восстановлено ROLLBACK. Значения последовательностей после вставок могут увеличиться.
