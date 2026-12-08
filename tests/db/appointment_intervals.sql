-- Run with psql -v ON_ERROR_STOP=1 against a test database after migrations 001 and 002.
BEGIN;

SET LOCAL TIME ZONE 'America/New_York';

DO $$
DECLARE
    test_specialty bigint;
    first_doctor bigint;
    second_doctor bigint;
    first_patient bigint;
    second_patient bigint;
    first_appointment bigint;
    test_case record;
    failed_constraint text;
BEGIN
    INSERT INTO specialty (name)
    VALUES ('02.3 interval test') RETURNING specialty_id INTO test_specialty;

    INSERT INTO doctor (specialty_id, license_number, full_name)
    VALUES (test_specialty, 'test-203-doc-1', 'Test doctor 1')
    RETURNING doctor_id INTO first_doctor;

    INSERT INTO doctor (specialty_id, license_number, full_name)
    VALUES (test_specialty, 'test-203-doc-2', 'Test doctor 2')
    RETURNING doctor_id INTO second_doctor;

    INSERT INTO patient (medical_record_number, full_name, birth_date)
    VALUES ('test-203-pat-1', 'Test patient 1', DATE '1990-01-01')
    RETURNING patient_id INTO first_patient;

    INSERT INTO patient (medical_record_number, full_name, birth_date)
    VALUES ('test-203-pat-2', 'Test patient 2', DATE '1991-01-01')
    RETURNING patient_id INTO second_patient;

    INSERT INTO appointment (doctor_id, patient_id, scheduled_at, duration_minutes)
    VALUES (first_doctor, first_patient, TIMESTAMPTZ '2030-01-15 10:00+03', 30)
    RETURNING appointment_id INTO first_appointment;

    FOR test_case IN
        SELECT * FROM (VALUES
            ('same doctor', first_doctor, second_patient, TIMESTAMPTZ '2030-01-15 10:20+03', 20,
                'appointment_doctor_no_overlap'),
            ('same patient with a UTC timestamp', second_doctor, first_patient, TIMESTAMPTZ '2030-01-15 07:20+00', 20,
                'appointment_patient_no_overlap'),
            ('too short', second_doctor, second_patient, TIMESTAMPTZ '2030-01-15 12:00+03', 9,
                'appointment_duration_ck'),
            ('too long', second_doctor, second_patient, TIMESTAMPTZ '2030-01-15 13:00+03', 241,
                'appointment_duration_ck')
        ) AS cases(label, doctor_id, patient_id, starts_at, duration_minutes, expected_constraint)
    LOOP
        BEGIN
            INSERT INTO appointment (doctor_id, patient_id, scheduled_at, duration_minutes)
            VALUES (test_case.doctor_id, test_case.patient_id, test_case.starts_at, test_case.duration_minutes);
            RAISE EXCEPTION '%: expected rejection', test_case.label;
        EXCEPTION WHEN exclusion_violation OR check_violation THEN
            GET STACKED DIAGNOSTICS failed_constraint = CONSTRAINT_NAME;
            IF failed_constraint IS DISTINCT FROM test_case.expected_constraint THEN
                RAISE EXCEPTION '%: expected %, got %', test_case.label,
                    test_case.expected_constraint, failed_constraint;
            END IF;
        END;
    END LOOP;

    -- The preceding appointment ends at exactly this time.
    INSERT INTO appointment (doctor_id, patient_id, scheduled_at, duration_minutes, status)
    VALUES (first_doctor, first_patient, TIMESTAMPTZ '2030-01-15 07:30+00', 10, 'completed');

    BEGIN
        INSERT INTO appointment (doctor_id, patient_id, scheduled_at, duration_minutes)
        VALUES (first_doctor, second_patient, TIMESTAMPTZ '2030-01-15 10:30+03', 20);
        RAISE EXCEPTION 'completed appointment: expected rejection';
    EXCEPTION WHEN exclusion_violation THEN
        GET STACKED DIAGNOSTICS failed_constraint = CONSTRAINT_NAME;
        IF failed_constraint IS DISTINCT FROM 'appointment_doctor_no_overlap' THEN
            RAISE;
        END IF;
    END;

    UPDATE appointment SET status = 'cancelled' WHERE appointment_id = first_appointment;
    INSERT INTO appointment (doctor_id, patient_id, scheduled_at, duration_minutes)
    VALUES (first_doctor, first_patient, TIMESTAMPTZ '2030-01-15 10:00+03', 30);

    INSERT INTO appointment (doctor_id, patient_id, scheduled_at, duration_minutes)
    VALUES (second_doctor, second_patient, TIMESTAMPTZ '2030-01-15 12:00+03', 240);

    RAISE NOTICE '02.3 appointment interval tests passed';
END;
$$;

ROLLBACK;
