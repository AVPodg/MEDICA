SELECT appointment_id, patient_id, doctor_id, scheduled_at,
         duration_minutes, status, COALESCE(complaint, '')
  FROM appointment
  WHERE appointment_id = $1
