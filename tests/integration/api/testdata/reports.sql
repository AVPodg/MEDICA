
  INSERT INTO appointment(patient_id,doctor_id,scheduled_at,duration_minutes) VALUES
    (1,1,'2030-01-07T10:00:00+03:00',30),
    (1,1,'2030-01-07T11:00:00+03:00',30),
    (1,1,'2030-01-07T12:00:00+03:00',20),
    (1,1,'2030-01-15T10:00:00+03:00',30),
    (1,1,'2030-01-16T10:00:00+03:00',30),
    (1,1,'2030-03-01T10:00:00+03:00',30),
    (1,1,'2030-03-02T10:00:00+03:00',30),
    (1,1,'2030-03-03T10:00:00+03:00',30);
  SELECT close_visit(2,'Done','[]','[]');
  SELECT close_visit(3,'Done','[]','[]');
  SELECT cancel(4);
  SELECT close_visit(appointment_id,'Done','[{"diagnosis_id":1,"is_primary":true}]',
    '[{"medication_name":"M","single_dose":1,"dose_unit":"mg","times_per_day":1,"duration_days":1}]')
  FROM appointment WHERE appointment_id>=5;
  REFRESH MATERIALIZED VIEW weekly_doctor_workload;
