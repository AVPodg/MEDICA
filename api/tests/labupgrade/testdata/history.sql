INSERT INTO specialty (name) VALUES ('Therapy');
INSERT INTO doctor (specialty_id, full_name, license_number)
VALUES (1, 'Doctor One', 'D1'), (1, 'Doctor Two', 'D2');
INSERT INTO patient (medical_record_number, full_name, birth_date)
VALUES ('P1', 'Patient One', '2000-01-01'), ('P2', 'Patient Two', '1990-01-01');
INSERT INTO diagnosis (code, name) VALUES ('Z00', 'Examination');

INSERT INTO appointment (doctor_id, patient_id, scheduled_at, duration_minutes, status, complaint) VALUES
    (1, 1, '2025-01-10 10:00+03', 30, 'completed', 'First visit'),
    (1, 1, '2025-01-10 10:30+03', 20, 'scheduled', NULL),
    (1, 1, '2025-01-10 10:10+03', 20, 'cancelled', NULL),
    (2, 2, '2025-01-10 11:00+03', 20, 'completed', NULL);
INSERT INTO appointment_diagnosis (appointment_id, diagnosis_id, is_primary) VALUES (1, 1, true);
INSERT INTO prescription (appointment_id, medication_name, single_dose, dose_unit, times_per_day, duration_days)
VALUES (1, 'Test', 1, 'unit', 1, 3);
