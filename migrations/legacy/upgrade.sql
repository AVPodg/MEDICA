\set ON_ERROR_STOP on
BEGIN;

\set migration_runner_lock 84959893734209
SELECT pg_advisory_xact_lock(:migration_runner_lock);
LOCK TABLE appointment IN SHARE ROW EXCLUSIVE MODE;

CREATE TABLE IF NOT EXISTS schema_migrations (
    version bigint PRIMARY KEY,
    filename text NOT NULL,
    applied_at timestamptz NOT NULL DEFAULT now()
);

SELECT EXISTS (
    SELECT FROM schema_migrations
    WHERE version = 2 AND filename = '000002_prevent_appointment_overlap.up.sql'
) AS already_upgraded \gset

\if :already_upgraded
    \echo 'Lab schema is already upgraded.'
\else
    \ir check_appointment_history.sql

    SELECT EXISTS (
        SELECT FROM schema_migrations
        WHERE version = 1 AND filename = '000001_init_schema.up.sql'
    ) AS has_initial_schema \gset

    \if :has_initial_schema
        \echo 'Keeping existing medical conclusions.'
    \else
        LOCK TABLE specialty, patient, doctor, diagnosis, appointment_diagnosis, prescription IN ACCESS SHARE MODE;

        CREATE TABLE medical_conclusion (
            appointment_id bigint NOT NULL,
            conclusion_text text NOT NULL,
            recorded_at timestamptz NOT NULL DEFAULT now(),
            CONSTRAINT medical_conclusion_pk PRIMARY KEY (appointment_id),
            CONSTRAINT medical_conclusion_appointment_fk FOREIGN KEY (appointment_id)
                REFERENCES appointment (appointment_id) ON DELETE RESTRICT,
            CONSTRAINT medical_conclusion_text_not_blank CHECK (length(btrim(conclusion_text)) > 0)
        );

        INSERT INTO schema_migrations (version, filename) VALUES (1, '000001_init_schema.up.sql');
    \endif

    \ir ../000002_prevent_appointment_overlap.up.sql
    INSERT INTO schema_migrations (version, filename) VALUES (2, '000002_prevent_appointment_overlap.up.sql');
\endif

COMMIT;
