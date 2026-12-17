-- На момент $1 ищем пациентов с завершённым визитом (EXISTS) и без будущей
-- запланированной записи (NOT EXISTS). Отменённые визиты не мешают отбору.
SELECT patient.patient_id, patient.medical_record_number, patient.full_name
FROM patient
WHERE EXISTS (
    SELECT 1
    FROM appointment AS past
    WHERE past.patient_id = patient.patient_id
      AND past.status = 'completed'
      AND past.scheduled_at <= $1::timestamptz
)
AND NOT EXISTS (
    SELECT 1
    FROM appointment AS upcoming
    WHERE upcoming.patient_id = patient.patient_id
      AND upcoming.status = 'scheduled'
      AND upcoming.scheduled_at > $1::timestamptz
)
ORDER BY patient.patient_id;
