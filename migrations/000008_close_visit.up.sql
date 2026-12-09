BEGIN;

CREATE FUNCTION close_visit(
    p_appointment_id bigint,
    p_conclusion_text text,
    p_diagnoses jsonb DEFAULT '[]',
    p_prescriptions jsonb DEFAULT '[]'
) RETURNS bigint
LANGUAGE plpgsql
AS $$
BEGIN
    PERFORM 1 FROM appointment
    WHERE appointment_id = p_appointment_id AND status = 'scheduled'
    FOR UPDATE;

    IF NOT FOUND THEN
        RAISE EXCEPTION 'Appointment % does not exist or is not scheduled', p_appointment_id
            USING ERRCODE = '55000';
    END IF;
    IF jsonb_typeof(p_diagnoses) IS DISTINCT FROM 'array'
       OR jsonb_typeof(p_prescriptions) IS DISTINCT FROM 'array' THEN
        RAISE EXCEPTION 'Diagnoses and prescriptions must be arrays' USING ERRCODE = '22023';
    END IF;

    INSERT INTO medical_conclusion (appointment_id, conclusion_text)
    VALUES (p_appointment_id, p_conclusion_text)
    ON CONFLICT (appointment_id) DO UPDATE
    SET conclusion_text = EXCLUDED.conclusion_text, recorded_at = now();

    INSERT INTO appointment_diagnosis (appointment_id, diagnosis_id, is_primary, notes)
    SELECT p_appointment_id, diagnosis_id, coalesce(is_primary, false), notes
    FROM jsonb_to_recordset(p_diagnoses)
        AS diagnosis_input(diagnosis_id bigint, is_primary boolean, notes text);

    INSERT INTO prescription (
        appointment_id, medication_name, single_dose, dose_unit, times_per_day, duration_days, instructions
    )
    SELECT p_appointment_id, medication_name, single_dose, dose_unit, times_per_day, duration_days, instructions
    FROM jsonb_to_recordset(p_prescriptions) AS prescription_input(
        medication_name text, single_dose numeric, dose_unit text,
        times_per_day integer, duration_days integer, instructions text
    );

    UPDATE appointment SET status = 'completed' WHERE appointment_id = p_appointment_id;
    RETURN p_appointment_id;
END;
$$;

COMMIT;
