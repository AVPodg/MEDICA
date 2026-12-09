SELECT a.appointment_id, a.patient_id, a.doctor_id, a.scheduled_at
FROM appointment AS a
WHERE a.status = 'completed'
  AND NOT EXISTS (
      SELECT 1
      FROM medical_conclusion AS mc
      WHERE mc.appointment_id = a.appointment_id
  )
ORDER BY a.scheduled_at DESC, a.appointment_id DESC;
