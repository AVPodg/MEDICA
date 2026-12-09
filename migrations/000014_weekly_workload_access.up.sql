BEGIN;

-- Invoker rights: only the migration owner may change these grants.
CREATE OR REPLACE FUNCTION public.configure_app_access(app_role name)
RETURNS void
LANGUAGE plpgsql
SET search_path = pg_catalog, public, pg_temp
AS $$
DECLARE
    relation record;
    operation_signature text;
    operation_oid regprocedure;
BEGIN
    IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname = app_role) THEN
        RAISE EXCEPTION 'Application role % does not exist', app_role;
    END IF;
    IF EXISTS (SELECT FROM pg_roles WHERE rolname = app_role
        AND (rolsuper OR rolcreaterole OR rolcreatedb OR rolreplication OR rolbypassrls))
       OR pg_has_role(app_role, current_user, 'MEMBER')
       OR has_database_privilege(app_role, current_database(), 'CREATE')
       OR has_schema_privilege(app_role, 'public', 'CREATE') THEN
        RAISE EXCEPTION 'Application role % must not have administrative or schema CREATE privileges; check db/configure-schema-access.sql', app_role;
    END IF;
    IF NOT has_schema_privilege(app_role, 'public', 'USAGE') THEN
        RAISE EXCEPTION 'Grant schema USAGE with db/configure-schema-access.sql first';
    END IF;

    EXECUTE format('REVOKE ALL ON ALL TABLES IN SCHEMA public FROM PUBLIC, %I', app_role);
    EXECUTE format('REVOKE ALL ON ALL SEQUENCES IN SCHEMA public FROM PUBLIC, %I', app_role);
    EXECUTE format('REVOKE ALL ON ALL FUNCTIONS IN SCHEMA public FROM PUBLIC, %I', app_role);
    -- Table-level REVOKE does not remove previously granted column privileges.
    FOR relation IN
        SELECT c.relname, string_agg(format('%I', a.attname), ', ' ORDER BY a.attnum) AS columns
        FROM pg_class c JOIN pg_attribute a ON a.attrelid = c.oid
        WHERE c.relnamespace = 'public'::regnamespace
          AND c.relkind IN ('r', 'p', 'v', 'm', 'f')
          AND a.attnum > 0 AND NOT a.attisdropped
        GROUP BY c.oid, c.relname
    LOOP
        EXECUTE format('REVOKE ALL (%s) ON TABLE public.%I FROM PUBLIC, %I',
            relation.columns, relation.relname, app_role);
    END LOOP;

    EXECUTE format('GRANT SELECT ON public.specialty, public.patient, public.doctor,
        public.diagnosis, public.appointment, public.appointment_diagnosis,
        public.prescription, public.medical_conclusion, public.doctor_schedule, public.patient_visit_history, public.weekly_doctor_workload TO %I', app_role);
    EXECUTE format('GRANT DELETE ON public.specialty, public.patient, public.doctor, public.diagnosis TO %I', app_role);
    EXECUTE format('GRANT INSERT (name), UPDATE (name) ON public.specialty TO %I', app_role);
    EXECUTE format('GRANT INSERT (medical_record_number, full_name, birth_date, phone),
        UPDATE (medical_record_number, full_name, birth_date, phone) ON public.patient TO %I', app_role);
    EXECUTE format('GRANT INSERT (specialty_id, license_number, full_name, is_active),
        UPDATE (specialty_id, license_number, full_name, is_active) ON public.doctor TO %I', app_role);
    EXECUTE format('GRANT INSERT (code, name), UPDATE (code, name) ON public.diagnosis TO %I', app_role);
    EXECUTE format('GRANT USAGE ON SEQUENCE public.specialty_specialty_id_seq,
        public.patient_patient_id_seq, public.doctor_doctor_id_seq, public.diagnosis_diagnosis_id_seq TO %I', app_role);

    -- Apply globally for this owner: per-schema REVOKE cannot remove PUBLIC's
    -- global default EXECUTE. Future helpers stay private until explicitly allowed.
    ALTER DEFAULT PRIVILEGES REVOKE EXECUTE ON FUNCTIONS FROM PUBLIC;
    FOR operation_signature IN SELECT unnest(ARRAY[
        'public.book(bigint,bigint,timestamptz,integer,text)',
        'public.register_and_book(varchar,text,date,varchar,bigint,timestamptz,integer,text)',
        'public.reschedule(bigint,timestamptz,integer)',
        'public.cancel(bigint)',
        'public.close_visit(bigint,text,jsonb,jsonb)'
    ]) LOOP
        operation_oid := to_regprocedure(operation_signature);
        IF operation_oid IS NOT NULL THEN
            EXECUTE format('ALTER FUNCTION %s SECURITY DEFINER', operation_oid);
            EXECUTE format('ALTER FUNCTION %s SET search_path = pg_catalog, public, pg_temp', operation_oid);
            EXECUTE format('GRANT EXECUTE ON FUNCTION %s TO %I', operation_oid, app_role);
        END IF;
    END LOOP;

    -- Inherited privileges cannot be removed by revoking direct grants.
    -- Reject such a role instead of silently leaving a clinical bypass.
    FOR relation IN SELECT unnest(ARRAY[
        'appointment', 'appointment_diagnosis', 'prescription', 'medical_conclusion',
        'audit_log', 'schema_migrations'
    ]) AS relname LOOP
        IF to_regclass('public.' || relation.relname) IS NOT NULL AND (
            has_table_privilege(app_role, 'public.' || relation.relname, 'INSERT,UPDATE,DELETE,TRUNCATE,TRIGGER,REFERENCES')
            OR has_any_column_privilege(app_role, 'public.' || relation.relname, 'INSERT,UPDATE,REFERENCES')
        ) THEN
            RAISE EXCEPTION 'Application role % inherits forbidden privileges on %', app_role, relation.relname;
        END IF;
    END LOOP;
END;
$$;

REVOKE ALL ON FUNCTION public.configure_app_access(name) FROM PUBLIC;
SELECT public.configure_app_access(
    COALESCE(NULLIF(current_setting('medica.app_role', true), ''), 'medica_app')::name
);

COMMIT;
