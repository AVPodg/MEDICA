-- $1: ID врача (bigint), $2: начало периода, $3: конец (timestamptz).
SELECT appointment_id, doctor_id, doctor_name, patient_id, patient_name,
       scheduled_at, duration_minutes, status
FROM doctor_schedule
WHERE doctor_id = $1 AND scheduled_at >= $2 AND scheduled_at < $3
ORDER BY scheduled_at, appointment_id;
