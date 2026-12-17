-- $3 — начало дня приёма в 08:00 МСК. При переносе сохраняем длительность
-- и не учитываем старый интервал текущей записи ($5).
WITH grid AS (
    SELECT t AS starts_at, t + make_interval(mins => $4) AS ends_at
    FROM generate_series($3::timestamptz, $3::timestamptz + interval '12 hours',
                         interval '30 minutes') AS t
)
SELECT to_char(starts_at AT TIME ZONE 'Europe/Moscow', 'HH24:MI')
FROM grid
WHERE starts_at > now() AND ends_at <= $3::timestamptz + interval '12 hours'
  AND NOT EXISTS (
      SELECT 1 FROM appointment a
      WHERE (a.patient_id = $1 OR a.doctor_id = $2)
        AND a.appointment_id <> $5 AND a.status IN ('scheduled', 'completed')
        AND a.scheduled_at < ends_at
        AND a.scheduled_at + make_interval(mins => a.duration_minutes) > starts_at
  )
ORDER BY starts_at
