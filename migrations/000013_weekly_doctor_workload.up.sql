BEGIN;

-- Развитие материализованной сводки из ЛР № 3 (task_3.sql).
CREATE MATERIALIZED VIEW weekly_doctor_workload AS
WITH weekly_totals AS (
    SELECT
        DATE_TRUNC('week', app.scheduled_at AT TIME ZONE 'Europe/Moscow')::date AS week_start,
        d.doctor_id,
        d.full_name AS doctor_name,
        d.specialty_id,
        sp.name AS specialty_name,
        COUNT(*) AS total_appointments,
        COUNT(*) FILTER (WHERE app.status = 'completed') AS completed_appointments,
        COUNT(*) FILTER (WHERE app.status = 'cancelled') AS cancelled_appointments,
        COALESCE(SUM(app.duration_minutes) FILTER (WHERE app.status <> 'cancelled'), 0) AS booked_minutes
    FROM appointment AS app
    JOIN doctor AS d ON d.doctor_id = app.doctor_id
    JOIN specialty AS sp ON sp.specialty_id = d.specialty_id
    GROUP BY week_start, d.doctor_id, d.full_name, d.specialty_id, sp.name
)
SELECT week_start, doctor_id, doctor_name, specialty_id, specialty_name,
       total_appointments, completed_appointments, cancelled_appointments,
       cancelled_appointments::numeric / total_appointments AS cancellation_rate,
       booked_minutes,
       RANK() OVER (
           PARTITION BY week_start, specialty_id ORDER BY booked_minutes DESC
       ) AS workload_rank
FROM weekly_totals;

COMMIT;
