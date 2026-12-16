BEGIN;

CREATE FUNCTION register_and_book(
    p_register_and_book varchar(20),
    p_full_name text,
    p_birth_date date,
    p_phone varchar(20),
    p_doctor_id bigint,
    p_scheduled_at timestamptz,
    p_duration_minutes integer,
    p_complaint text
) RETURNS TABLE (patient_id bigint, appointment_id bigint)
LANGUAGE plpgsql
AS $$
DECLARE
    v_patient_id bigint;
BEGIN
    INSERT INTO patient AS new_patient (medical_record_number, full_name, birth_date, phone)
    VALUES (p_register_and_book, p_full_name, p_birth_date, p_phone)
    RETURNING new_patient.patient_id INTO v_patient_id;

    RETURN QUERY
        SELECT v_patient_id, book(
            v_patient_id, p_doctor_id, p_scheduled_at, p_duration_minutes, p_complaint
        );
END;
$$;

COMMIT;
