BEGIN;

CREATE FUNCTION check_appointment_status_transition()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
    IF TG_OP = 'INSERT' THEN
        IF NEW.status <> 'scheduled' THEN
            RAISE EXCEPTION 'New appointments must be scheduled' USING ERRCODE = '55000';
        END IF;
        RETURN NEW;
    END IF;

    IF OLD.status = NEW.status THEN
        RETURN NEW;
    END IF;
    IF OLD.status <> 'scheduled' THEN
        RAISE EXCEPTION 'Appointment % does not exist or is not scheduled', OLD.appointment_id
            USING ERRCODE = '55000';
    END IF;

    IF NEW.status = 'completed' THEN
        IF NOT EXISTS (
            SELECT FROM medical_conclusion
            WHERE appointment_id = NEW.appointment_id AND conclusion_text ~ '[^[:space:]]'
        ) THEN
            RAISE EXCEPTION 'A completed appointment requires a conclusion' USING ERRCODE = '23514';
        END IF;
        IF EXISTS (
            SELECT FROM appointment_diagnosis
            WHERE appointment_id = NEW.appointment_id
            GROUP BY appointment_id
            HAVING count(*) FILTER (WHERE is_primary) <> 1
        ) THEN
            RAISE EXCEPTION 'One diagnosis must be primary' USING ERRCODE = '23514';
        END IF;
    END IF;
    RETURN NEW;
END;
$$;

CREATE TRIGGER appointment_check_status_transition
BEFORE INSERT OR UPDATE OF status ON appointment
FOR EACH ROW EXECUTE FUNCTION check_appointment_status_transition();

COMMIT;
