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
