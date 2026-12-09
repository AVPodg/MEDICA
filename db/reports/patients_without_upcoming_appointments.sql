SELECT patient.patient_id, patient.medical_record_number, patient.full_name
FROM patient
WHERE EXISTS (
    SELECT 1
    FROM appointment AS completed_visit
    WHERE completed_visit.patient_id = patient.patient_id
      AND completed_visit.status = 'completed'
)
AND NOT EXISTS (
    SELECT 1
    FROM appointment AS future_booking
    WHERE future_booking.patient_id = patient.patient_id
      AND future_booking.status = 'scheduled'
      AND future_booking.scheduled_at > $1::timestamptz
)
ORDER BY patient.patient_id;
