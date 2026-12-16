BEGIN;

CREATE FUNCTION book(
    p_patient_id bigint,
    p_doctor_id bigint,
    p_scheduled_at timestamptz,
    p_duration_minutes integer,
    p_complaint text
) RETURNS bigint
LANGUAGE sql
AS $$
    INSERT INTO appointment (
        patient_id, doctor_id, scheduled_at, duration_minutes, complaint, status
    )
    VALUES (
        p_patient_id, p_doctor_id, p_scheduled_at,
        p_duration_minutes, p_complaint, 'scheduled'
    )
    RETURNING appointment_id;
$$;

CREATE FUNCTION check_appointment_doctor_active()
RETURNS trigger
LANGUAGE plpgsql
AS $$
DECLARE
    doctor_active boolean;
BEGIN
    SELECT d.is_active
      INTO doctor_active
      FROM doctor AS d
     WHERE d.doctor_id = NEW.doctor_id
       FOR SHARE;

    IF doctor_active IS FALSE THEN
        RAISE EXCEPTION 'Doctor % does not accept appointments', NEW.doctor_id
            USING ERRCODE = '23514';
    END IF;

    RETURN NEW;
END;
$$;

CREATE TRIGGER appointment_check_doctor_active
BEFORE INSERT OR UPDATE OF doctor_id, scheduled_at, duration_minutes, status
ON appointment
FOR EACH ROW
WHEN (NEW.status = 'scheduled')
EXECUTE FUNCTION check_appointment_doctor_active();

COMMIT;