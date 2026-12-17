SELECT appointment_id, patient_id, doctor_id, scheduled_at,
       duration_minutes, status, COALESCE(complaint, '')
FROM appointment
WHERE patient_id = $1 AND ($2::bigint IS NULL OR appointment_id = $2)
ORDER BY scheduled_at, appointment_id
