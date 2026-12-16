DO $$
DECLARE
    original record;
    current_rows jsonb;
BEGIN
    FOR original IN SELECT * FROM history_before ORDER BY table_name LOOP
        EXECUTE format(
            'SELECT coalesce(jsonb_agg(to_jsonb(entry) ORDER BY to_jsonb(entry)::text), ''[]''::jsonb) FROM public.%I AS entry',
            original.table_name
        ) INTO current_rows;
        IF current_rows IS DISTINCT FROM original.original_rows THEN
            RAISE EXCEPTION 'Legacy rows changed in table %', original.table_name;
        END IF;
    END LOOP;
END;
$$;

REFRESH MATERIALIZED VIEW public.weekly_doctor_workload;
