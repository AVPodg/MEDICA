BEGIN;

-- Расписание на основе total_appointment из ЛР № 3, задача 2.1.
CREATE VIEW doctor_schedule AS
SELECT
    app.appointment_id,
    d.doctor_id,
    d.full_name AS doctor_name,
    p.patient_id,
    p.full_name AS patient_name,
    app.scheduled_at,
    app.duration_minutes,
    app.status
FROM appointment AS app
JOIN doctor AS d ON app.doctor_id = d.doctor_id
JOIN patient AS p ON app.patient_id = p.patient_id;

CREATE VIEW patient_visit_history AS
SELECT
    app.appointment_id,
    app.patient_id,
    d.doctor_id,
    d.full_name AS doctor_name,
    app.scheduled_at,
    app.duration_minutes,
    app.status,
    mc.conclusion_text,
    diag.code AS primary_diagnosis_code,
    diag.name AS primary_diagnosis_name
FROM appointment AS app
JOIN doctor AS d ON app.doctor_id = d.doctor_id
LEFT JOIN medical_conclusion AS mc ON mc.appointment_id = app.appointment_id
LEFT JOIN appointment_diagnosis AS ad
    ON ad.appointment_id = app.appointment_id AND ad.is_primary
LEFT JOIN diagnosis AS diag ON diag.diagnosis_id = ad.diagnosis_id;

COMMIT;
