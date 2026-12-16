
  INSERT INTO specialty(name) VALUES ('Therapy'),('Other');
  INSERT INTO doctor(specialty_id,license_number,full_name) VALUES (1,'D1','Doctor'),(2,'D2','Other Doctor');
  INSERT INTO patient(medical_record_number,full_name,birth_date) VALUES ('P1','Patient','2000-01-01');
  INSERT INTO diagnosis(code,name) VALUES ('J06.9','Diagnosis');
  ALTER TABLE appointment DISABLE TRIGGER appointment_check_status_transition;
  INSERT INTO appointment(patient_id,doctor_id,scheduled_at,status) VALUES (1,1,'2020-01-01T10:00:00+03:00','completed');
ALTER TABLE appointment ENABLE TRIGGER appointment_check_status_transition;
