-- История по карте пациента $1 от новых визитов к старым. Представление
-- использует LEFT JOIN, чтобы сохранить приёмы без заключения или диагноза.
SELECT appointment_id, patient_id, doctor_id, doctor_name, scheduled_at,
       duration_minutes, status, conclusion_text, primary_diagnosis_code,
       primary_diagnosis_name
FROM patient_visit_history
WHERE patient_id = $1
ORDER BY scheduled_at DESC, appointment_id DESC;
