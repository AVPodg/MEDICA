-- Назначения препарата $4 у врачей специальности $1 за период [$2, $3).
-- Фильтруем по началу приёма, возвращаем отдельную строку для каждого назначения.
SELECT prescription.prescription_id, appointment.appointment_id, appointment.patient_id,
       doctor.doctor_id, doctor.full_name AS doctor_name, doctor.specialty_id,
       appointment.scheduled_at, prescription.medication_name, prescription.single_dose, prescription.dose_unit,
       prescription.times_per_day, prescription.duration_days, prescription.instructions
FROM prescription
JOIN appointment ON appointment.appointment_id = prescription.appointment_id
JOIN doctor ON doctor.doctor_id = appointment.doctor_id
WHERE doctor.specialty_id = $1
  AND appointment.scheduled_at >= $2::timestamptz
  AND appointment.scheduled_at < $3::timestamptz
  AND prescription.medication_name = $4
ORDER BY appointment.scheduled_at, prescription.prescription_id;
