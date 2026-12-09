-- $1 — ID специальности, $2/$3 — начало/конец периода (timestamptz),
-- $4 — минимальное число завершённых визитов (включительно).
SELECT diag.diagnosis_id, diag.code, diag.name, COUNT(*) AS visit_count
FROM appointment AS app
JOIN doctor AS d ON d.doctor_id = app.doctor_id
JOIN appointment_diagnosis AS ad
    ON ad.appointment_id = app.appointment_id AND ad.is_primary
JOIN diagnosis AS diag ON diag.diagnosis_id = ad.diagnosis_id
WHERE d.specialty_id = $1
  AND app.status = 'completed'
  AND app.scheduled_at >= $2::timestamptz
  AND app.scheduled_at < $3::timestamptz
GROUP BY diag.diagnosis_id, diag.code, diag.name
HAVING COUNT(*) >= $4::bigint
ORDER BY visit_count DESC, diag.code, diag.diagnosis_id;
