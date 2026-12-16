BEGIN;

ALTER TABLE appointment
    DROP CONSTRAINT appointment_doctor_no_overlap,
    DROP CONSTRAINT appointment_patient_no_overlap,
    ADD CONSTRAINT appointment_doctor_time_uk UNIQUE (doctor_id, scheduled_at),
    ADD CONSTRAINT appointment_patient_time_uk UNIQUE (patient_id, scheduled_at);

COMMIT;
