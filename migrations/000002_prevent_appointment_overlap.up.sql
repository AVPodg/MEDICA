BEGIN;

-- A closed range containing one identifier overlaps only the same identifier.
ALTER TABLE appointment
    DROP CONSTRAINT appointment_doctor_time_uk,
    DROP CONSTRAINT appointment_patient_time_uk,
    ADD CONSTRAINT appointment_doctor_no_overlap
        EXCLUDE USING gist (
            (numrange(doctor_id::numeric, doctor_id::numeric, '[]')) WITH &&,
            (tstzrange(
                scheduled_at,
                ((scheduled_at AT TIME ZONE 'UTC')
                    + make_interval(mins => duration_minutes)) AT TIME ZONE 'UTC',
                '[)'
            )) WITH &&
        ) WHERE (status IN ('scheduled', 'completed')),
    ADD CONSTRAINT appointment_patient_no_overlap
        EXCLUDE USING gist (
            (numrange(patient_id::numeric, patient_id::numeric, '[]')) WITH &&,
            (tstzrange(
                scheduled_at,
                ((scheduled_at AT TIME ZONE 'UTC')
                    + make_interval(mins => duration_minutes)) AT TIME ZONE 'UTC',
                '[)'
            )) WITH &&
        ) WHERE (status IN ('scheduled', 'completed'));

COMMIT;
