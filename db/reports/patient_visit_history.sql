-- $1: ID пациента (bigint).
SELECT appointment_id, patient_id, doctor_id, doctor_name, scheduled_at,
       duration_minutes, status, conclusion_text, primary_diagnosis_code,
       primary_diagnosis_name
FROM patient_visit_history
WHERE patient_id = $1
ORDER BY scheduled_at DESC, appointment_id DESC;
