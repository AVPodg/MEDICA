-- Повторно проверяем владельца и возможность изменения при вызове функции.
SELECT CASE WHEN $3::timestamptz IS NULL THEN cancel(appointment_id)
            ELSE reschedule(appointment_id, $3, duration_minutes) END
FROM appointment
WHERE patient_id = $1 AND appointment_id = $2
  AND status = 'scheduled' AND scheduled_at > now()
  AND ($3::timestamptz IS NULL OR $3 > now())
