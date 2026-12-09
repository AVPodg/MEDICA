-- $1 — ID специальности, $2/$3 — начало/конец периода (timestamptz),
-- $4 — точное название препарата.
SELECT p.prescription_id, app.appointment_id, app.patient_id,
       d.doctor_id, d.full_name AS doctor_name, d.specialty_id,
       app.scheduled_at, p.medication_name, p.single_dose, p.dose_unit,
       p.times_per_day, p.duration_days, p.instructions
FROM prescription AS p
JOIN appointment AS app ON app.appointment_id = p.appointment_id
JOIN doctor AS d ON d.doctor_id = app.doctor_id
WHERE d.specialty_id = $1
  AND app.scheduled_at >= $2::timestamptz
  AND app.scheduled_at < $3::timestamptz
  AND p.medication_name = $4
ORDER BY app.scheduled_at, p.prescription_id;
