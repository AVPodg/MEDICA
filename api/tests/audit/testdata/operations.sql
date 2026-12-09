-- Minimal test doubles for 05.2 when stages 03/04 have not been merged yet.
-- Real functions, when present, are tested instead of these doubles.
CREATE FUNCTION public.book(bigint, bigint, timestamptz, integer, text)
RETURNS bigint LANGUAGE sql AS $$
    INSERT INTO public.appointment(patient_id, doctor_id, scheduled_at, duration_minutes, complaint)
    VALUES ($1, $2, $3, $4, $5) RETURNING appointment_id;
$$;

CREATE FUNCTION public.register_and_book(varchar, text, date, varchar, bigint, timestamptz, integer, text)
RETURNS TABLE(patient_id bigint, appointment_id bigint) LANGUAGE plpgsql AS $$
DECLARE new_patient bigint;
BEGIN
    INSERT INTO public.patient(medical_record_number, full_name, birth_date, phone)
    VALUES ($1, $2, $3, $4) RETURNING public.patient.patient_id INTO new_patient;
    RETURN QUERY SELECT new_patient, public.book(new_patient, $5, $6, $7, $8);
END;
$$;

CREATE FUNCTION public.reschedule(bigint, timestamptz, integer)
RETURNS bigint LANGUAGE sql AS $$
    UPDATE public.appointment SET scheduled_at = $2, duration_minutes = $3
    WHERE appointment_id = $1 AND status = 'scheduled' RETURNING appointment_id;
$$;

CREATE FUNCTION public.cancel(bigint) RETURNS bigint LANGUAGE sql AS $$
    UPDATE public.appointment SET status = 'cancelled'
    WHERE appointment_id = $1 AND status = 'scheduled' RETURNING appointment_id;
$$;

CREATE FUNCTION public.close_visit(bigint, text, jsonb, jsonb)
RETURNS bigint LANGUAGE plpgsql AS $$
BEGIN
    INSERT INTO public.medical_conclusion(appointment_id, conclusion_text) VALUES ($1, $2);
    INSERT INTO public.appointment_diagnosis(appointment_id, diagnosis_id, is_primary)
    SELECT $1, diagnosis_id, is_primary FROM jsonb_to_recordset($3) AS d(diagnosis_id bigint, is_primary boolean);
    INSERT INTO public.prescription(appointment_id, medication_name, single_dose, dose_unit, times_per_day, duration_days)
    SELECT $1, medication_name, single_dose, dose_unit, times_per_day, duration_days
    FROM jsonb_to_recordset($4) AS p(medication_name text, single_dose numeric, dose_unit text, times_per_day integer, duration_days integer);
    UPDATE public.appointment SET status = 'completed' WHERE appointment_id = $1;
    RETURN $1;
END;
$$;
