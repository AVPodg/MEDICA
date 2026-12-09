BEGIN;

DO $$
DECLARE
    app_role name := COALESCE(NULLIF(current_setting('medica.app_role', true), ''), 'medica_app')::name;
    relation record;
    operation_signature text;
    operation_oid regprocedure;
BEGIN
    EXECUTE format('REVOKE ALL ON ALL TABLES IN SCHEMA public FROM %I', app_role);
    EXECUTE format('REVOKE ALL ON ALL SEQUENCES IN SCHEMA public FROM %I', app_role);
    EXECUTE format('REVOKE ALL ON ALL FUNCTIONS IN SCHEMA public FROM %I', app_role);
    FOR relation IN
        SELECT c.relname, string_agg(format('%I', a.attname), ', ' ORDER BY a.attnum) AS columns
        FROM pg_class c JOIN pg_attribute a ON a.attrelid = c.oid
        WHERE c.relnamespace = 'public'::regnamespace
          AND c.relkind IN ('r', 'p', 'v', 'm', 'f')
          AND a.attnum > 0 AND NOT a.attisdropped
        GROUP BY c.oid, c.relname
    LOOP
        EXECUTE format('REVOKE ALL (%s) ON TABLE public.%I FROM %I', relation.columns, relation.relname, app_role);
    END LOOP;
    FOR operation_signature IN SELECT unnest(ARRAY[
        'public.book(bigint,bigint,timestamptz,integer,text)',
        'public.register_and_book(varchar,text,date,varchar,bigint,timestamptz,integer,text)',
        'public.reschedule(bigint,timestamptz,integer)',
        'public.cancel(bigint)',
        'public.close_visit(bigint,text,jsonb,jsonb)'
    ]) LOOP
        operation_oid := to_regprocedure(operation_signature);
        IF operation_oid IS NOT NULL THEN
            EXECUTE format('ALTER FUNCTION %s SECURITY INVOKER', operation_oid);
            EXECUTE format('ALTER FUNCTION %s RESET search_path', operation_oid);
        END IF;
    END LOOP;
END;
$$;

DROP FUNCTION public.configure_app_access(name);
-- Restore the pre-05.2 function defaults. Application table access stays revoked.
ALTER DEFAULT PRIVILEGES GRANT EXECUTE ON FUNCTIONS TO PUBLIC;
GRANT EXECUTE ON ALL FUNCTIONS IN SCHEMA public TO PUBLIC;

COMMIT;
