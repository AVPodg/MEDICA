-- Две конкурирующие записи могут одновременно проверять пересечения
-- по врачу и пациенту. До INSERT последовательно берём блокировки
-- pg_advisory_xact_lock до конца транзакции (COMMIT или ROLLBACK).
-- Сначала врач (+ID), затем пациент (-ID). Знак разделяет ключи,
-- а одинаковый порядок захвата уменьшает риск взаимных блокировок.
-- MATERIALIZED и зависимость второго CTE от первого задают порядок
-- перед вызовом book. Сами пересечения запрещают EXCLUDE USING gist.
WITH doctor_lock AS MATERIALIZED (
    SELECT pg_advisory_xact_lock($2::bigint)
), patient_lock AS MATERIALIZED (
    SELECT pg_advisory_xact_lock(-($1::bigint)) FROM doctor_lock
)
SELECT book($1, $2, $3, $4, $5) FROM patient_lock
