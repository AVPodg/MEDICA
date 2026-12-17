-- Частота основных диагнозов по специальности $1 за период [$2, $3).
-- Считаем только завершённые приёмы. HAVING отбирает группы с числом визитов от $4.
SELECT diagnosis.diagnosis_id, diagnosis.code, diagnosis.name, COUNT(*) AS visit_count
FROM appointment
JOIN doctor ON doctor.doctor_id = appointment.doctor_id
JOIN appointment_diagnosis
    ON appointment_diagnosis.appointment_id = appointment.appointment_id
   AND appointment_diagnosis.is_primary
JOIN diagnosis ON diagnosis.diagnosis_id = appointment_diagnosis.diagnosis_id
WHERE doctor.specialty_id = $1
  AND appointment.status = 'completed'
  AND appointment.scheduled_at >= $2::timestamptz
  AND appointment.scheduled_at < $3::timestamptz
GROUP BY diagnosis.diagnosis_id, diagnosis.code, diagnosis.name
HAVING COUNT(*) >= $4::bigint
ORDER BY visit_count DESC, diagnosis.code, diagnosis.diagnosis_id;
