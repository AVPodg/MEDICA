-- Проверка целостности без параметров. Для завершённого приёма должно быть заключение.
-- NOT EXISTS оставляет только нарушения, где связанная строка отсутствует.
SELECT appointment.appointment_id, appointment.patient_id, appointment.doctor_id, appointment.scheduled_at
FROM appointment
WHERE appointment.status = 'completed'
  AND NOT EXISTS (
      SELECT 1
      FROM medical_conclusion
      WHERE medical_conclusion.appointment_id = appointment.appointment_id
  )
ORDER BY appointment.scheduled_at DESC, appointment.appointment_id DESC;
