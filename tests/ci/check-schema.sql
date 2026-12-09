DO $$
DECLARE
    table_name text;
BEGIN
    FOREACH table_name IN ARRAY ARRAY[
        'specialty', 'patient', 'doctor', 'diagnosis', 'appointment',
        'appointment_diagnosis', 'prescription', 'medical_conclusion'
    ] LOOP
        IF to_regclass('public.' || table_name) IS NULL THEN
            RAISE EXCEPTION 'Missing table: %', table_name;
        END IF;
    END LOOP;

    IF NOT EXISTS (SELECT FROM schema_migrations WHERE version = 1 AND filename = '000001_init_schema.up.sql') THEN
        RAISE EXCEPTION 'Initial schema migration was not recorded';
    END IF;
    IF has_table_privilege('medica_app', 'schema_migrations', 'INSERT') THEN
        RAISE EXCEPTION 'API role can write migration history';
    END IF;
END;
$$;
