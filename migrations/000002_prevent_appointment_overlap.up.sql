BEGIN;

CREATE EXTENSION IF NOT EXISTS btree_gist;

ALTER TABLE appointment
    DROP CONSTRAINT appointment_doctor_time_uk,
    DROP CONSTRAINT appointment_patient_time_uk,
    ADD CONSTRAINT appointment_doctor_no_overlap
        EXCLUDE USING gist (
            doctor_id WITH =,
            (tstzrange(
                scheduled_at,
                ((scheduled_at AT TIME ZONE 'UTC')
                    + make_interval(mins => duration_minutes)) AT TIME ZONE 'UTC',
                '[)'
            )) WITH &&
        ) WHERE (status IN ('scheduled', 'completed')),
    ADD CONSTRAINT appointment_patient_no_overlap
        EXCLUDE USING gist (
            patient_id WITH =,
            (tstzrange(
                scheduled_at,
                ((scheduled_at AT TIME ZONE 'UTC')
                    + make_interval(mins => duration_minutes)) AT TIME ZONE 'UTC',
                '[)'
            )) WITH &&
        ) WHERE (status IN ('scheduled', 'completed'));

COMMIT;
