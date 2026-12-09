BEGIN;

CREATE TABLE public.audit_log (
    audit_id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    table_name text NOT NULL,
    row_id bigint NOT NULL,
    operation text NOT NULL,
    changed_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    old_data jsonb,
    new_data jsonb,
    CONSTRAINT audit_log_table_ck CHECK (table_name IN ('appointment', 'prescription')),
    CONSTRAINT audit_log_operation_ck CHECK (operation IN ('INSERT', 'UPDATE', 'DELETE')),
    CONSTRAINT audit_log_values_ck CHECK (
        (operation = 'INSERT' AND old_data IS NULL AND new_data IS NOT NULL)
        OR (operation = 'UPDATE' AND old_data IS NOT NULL AND new_data IS NOT NULL)
        OR (operation = 'DELETE' AND old_data IS NOT NULL AND new_data IS NULL)
    )
);

-- No foreign key on row_id: the audit must survive deletion of the source row.
CREATE INDEX audit_log_row_idx ON public.audit_log (table_name, row_id, audit_id);

CREATE FUNCTION public.audit_row_change()
RETURNS trigger
LANGUAGE plpgsql
SET search_path = pg_catalog
AS $$
DECLARE
    old_values jsonb;
    new_values jsonb;
    record_id bigint;
BEGIN
    IF TG_OP IN ('UPDATE', 'DELETE') THEN
        old_values := to_jsonb(OLD);
    END IF;
    IF TG_OP IN ('INSERT', 'UPDATE') THEN
        new_values := to_jsonb(NEW);
    END IF;

    -- Each trigger supplies its table's primary key column as an argument.
    record_id := (COALESCE(new_values, old_values) ->> TG_ARGV[0])::bigint;

    INSERT INTO public.audit_log (table_name, row_id, operation, old_data, new_data)
    VALUES (TG_TABLE_NAME, record_id, TG_OP, old_values, new_values);

    -- The return value of an AFTER trigger is ignored.
    RETURN NULL;
END;
$$;

CREATE TRIGGER appointment_audit_change
AFTER INSERT OR UPDATE OR DELETE ON public.appointment
FOR EACH ROW EXECUTE FUNCTION public.audit_row_change('appointment_id');

CREATE TRIGGER prescription_audit_change
AFTER INSERT OR UPDATE OR DELETE ON public.prescription
FOR EACH ROW EXECUTE FUNCTION public.audit_row_change('prescription_id');

COMMIT;
