-- $1 — контрольное время (timestamptz). Будущая запись начинается строго позже.
SELECT p.patient_id, p.medical_record_number, p.full_name
FROM patient AS p
WHERE EXISTS (
    SELECT 1
    FROM appointment AS past
    WHERE past.patient_id = p.patient_id
      AND past.status = 'completed'
)
AND NOT EXISTS (
    SELECT 1
    FROM appointment AS upcoming
    WHERE upcoming.patient_id = p.patient_id
      AND upcoming.status = 'scheduled'
      AND upcoming.scheduled_at > $1::timestamptz
)
ORDER BY p.patient_id;
