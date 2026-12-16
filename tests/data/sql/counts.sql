SELECT
  (SELECT count(*) FROM specialty),
  (SELECT count(*) FROM doctor),
  (SELECT count(*) FROM patient),
  (SELECT count(*) FROM diagnosis),
  (SELECT count(*) FROM appointment),
  (SELECT count(*) FROM appointment_diagnosis),
  (SELECT count(*) FROM medical_conclusion),
  (SELECT count(*) FROM prescription);
