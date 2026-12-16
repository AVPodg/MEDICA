DO $$
DECLARE
    table_name text;
BEGIN
    IF to_regclass('public.schema_migrations') IS NOT NULL
       OR to_regclass('public.medical_conclusion') IS NOT NULL THEN
        RAISE EXCEPTION 'Use a separate, unmodified copy of the seven-table Lab2 database';
    END IF;
    FOREACH table_name IN ARRAY ARRAY[
        'specialty', 'patient', 'doctor', 'diagnosis',
        'appointment', 'appointment_diagnosis', 'prescription'
    ] LOOP
        IF to_regclass('public.' || table_name) IS NULL THEN
            RAISE EXCEPTION 'Missing legacy table: %', table_name;
        END IF;
    END LOOP;
END;
$$;

CREATE TEMP TABLE history_before (
    table_name text PRIMARY KEY,
    original_rows jsonb NOT NULL
) ON COMMIT DROP;

DO $$
DECLARE
    source_name text;
BEGIN
    FOREACH source_name IN ARRAY ARRAY[
        'specialty', 'patient', 'doctor', 'diagnosis',
        'appointment', 'appointment_diagnosis', 'prescription'
    ] LOOP
        EXECUTE format(
            'INSERT INTO history_before SELECT %L, coalesce(jsonb_agg(to_jsonb(entry) ORDER BY to_jsonb(entry)::text), ''[]''::jsonb) FROM public.%I AS entry',
            source_name, source_name
        );
    END LOOP;
END;
$$;

CREATE TABLE public.medical_conclusion (
    appointment_id bigint NOT NULL,
    conclusion_text text NOT NULL,
    recorded_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT medical_conclusion_pk PRIMARY KEY (appointment_id),
    CONSTRAINT medical_conclusion_appointment_fk FOREIGN KEY (appointment_id)
        REFERENCES public.appointment (appointment_id) ON DELETE RESTRICT,
    CONSTRAINT medical_conclusion_text_not_blank CHECK (length(btrim(conclusion_text)) > 0)
);

CREATE TABLE public.schema_migrations (
    version bigint PRIMARY KEY,
    filename text NOT NULL,
    applied_at timestamptz NOT NULL DEFAULT now()
);

INSERT INTO public.schema_migrations (version, filename)
VALUES (1, '000001_init_schema.up.sql');
