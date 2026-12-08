DO $$
DECLARE
    conflicting_pairs text;
BEGIN
    WITH active_visits AS NOT MATERIALIZED (
        SELECT appointment_id, doctor_id, patient_id,
               tstzrange(scheduled_at, scheduled_at + duration_minutes * interval '1 minute', '[)') AS slot
        FROM appointment
        WHERE status IN ('scheduled', 'completed')
    )
    SELECT string_agg(
        format('%s/%s (%s)', a.appointment_id, b.appointment_id,
            concat_ws(', ',
                CASE WHEN a.doctor_id = b.doctor_id THEN 'doctor' END,
                CASE WHEN a.patient_id = b.patient_id THEN 'patient' END)),
        ', ' ORDER BY a.appointment_id, b.appointment_id
    ) INTO conflicting_pairs
    FROM active_visits a
    JOIN active_visits b ON a.appointment_id < b.appointment_id
        AND a.slot && b.slot
        AND (a.doctor_id = b.doctor_id OR a.patient_id = b.patient_id);

    IF conflicting_pairs IS NOT NULL THEN
        RAISE EXCEPTION 'Overlapping appointment IDs: %', conflicting_pairs;
    END IF;
END;
$$;
