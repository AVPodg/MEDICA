-- Динамика основных диагнозов для специальности $1 за период [$2, $3).
-- GENERATE_SERIES строит календарь московских месяцев. CROSS JOIN с диагнозами
-- и LEFT JOIN со счётчиками сохраняют месяцы без визитов с нулевым значением.
-- LAG сравнивает с прошлым месяцем того же диагноза, у первого разность равна NULL.
WITH report_period AS (
    SELECT $2::timestamptz AS starts_at, $3::timestamptz AS ends_at
),
calendar_months AS (
    SELECT calendar.month_start::date AS month_start
    FROM report_period
    CROSS JOIN LATERAL GENERATE_SERIES(
        DATE_TRUNC('month', report_period.starts_at AT TIME ZONE 'Europe/Moscow'),
        DATE_TRUNC('month', report_period.ends_at AT TIME ZONE 'Europe/Moscow'),
        INTERVAL '1 month'
    ) AS calendar(month_start)
    WHERE calendar.month_start < (report_period.ends_at AT TIME ZONE 'Europe/Moscow')
      AND report_period.starts_at < report_period.ends_at
),
completed_visit_counts AS (
    SELECT
        DATE_TRUNC('month', appointment.scheduled_at AT TIME ZONE 'Europe/Moscow')::date AS month_start,
        appointment_diagnosis.diagnosis_id,
        COUNT(*) AS visit_count
    FROM appointment
    JOIN doctor ON doctor.doctor_id = appointment.doctor_id
    JOIN appointment_diagnosis
        ON appointment_diagnosis.appointment_id = appointment.appointment_id
       AND appointment_diagnosis.is_primary
    CROSS JOIN report_period
    WHERE doctor.specialty_id = $1
      AND appointment.status = 'completed'
      AND appointment.scheduled_at >= report_period.starts_at
      AND appointment.scheduled_at < report_period.ends_at
    GROUP BY month_start, appointment_diagnosis.diagnosis_id
),
monthly_counts AS (
    SELECT
        calendar_months.month_start,
        diagnosis.diagnosis_id,
        diagnosis.code AS diagnosis_code,
        diagnosis.name AS diagnosis_name,
        COALESCE(completed_visit_counts.visit_count, 0) AS visit_count
    FROM calendar_months
    CROSS JOIN diagnosis
    LEFT JOIN completed_visit_counts
        ON completed_visit_counts.month_start = calendar_months.month_start
       AND completed_visit_counts.diagnosis_id = diagnosis.diagnosis_id
)
SELECT
    month_start,
    diagnosis_id,
    diagnosis_code,
    diagnosis_name,
    visit_count,
    visit_count - LAG(visit_count) OVER (
        PARTITION BY diagnosis_id ORDER BY month_start
    ) AS visit_count_change
FROM monthly_counts
ORDER BY diagnosis_code, diagnosis_id, month_start;
