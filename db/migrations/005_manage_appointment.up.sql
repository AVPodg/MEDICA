BEGIN;

CREATE FUNCTION reschedule(
    p_appointment_id bigint,
    p_scheduled_at timestamptz,
    p_duration_minutes integer
) RETURNS bigint
LANGUAGE plpgsql
AS $$
DECLARE
    v_appointment_id bigint;
BEGIN
    IF NOT isfinite(p_scheduled_at) THEN
        RAISE EXCEPTION 'Appointment start must be a finite timestamp'
            USING ERRCODE = '22023';
    END IF;

    UPDATE appointment AS a
       SET scheduled_at = p_scheduled_at,
           duration_minutes = p_duration_minutes
     WHERE a.appointment_id = p_appointment_id
       AND a.status = 'scheduled'
    RETURNING a.appointment_id INTO v_appointment_id;

    IF NOT FOUND THEN
        RAISE EXCEPTION 'Appointment % does not exist or is not scheduled', p_appointment_id
            USING ERRCODE = '55000';
    END IF;

    RETURN v_appointment_id;
END;
$$;

CREATE FUNCTION cancel(p_appointment_id bigint)
RETURNS bigint
LANGUAGE plpgsql
AS $$
DECLARE
    v_appointment_id bigint;
BEGIN
    UPDATE appointment AS a
       SET status = 'cancelled'
     WHERE a.appointment_id = p_appointment_id
       AND a.status = 'scheduled'
    RETURNING a.appointment_id INTO v_appointment_id;

    IF NOT FOUND THEN
        RAISE EXCEPTION 'Appointment % does not exist or is not scheduled', p_appointment_id
            USING ERRCODE = '55000';
    END IF;

    RETURN v_appointment_id;
END;
$$;

COMMIT;
