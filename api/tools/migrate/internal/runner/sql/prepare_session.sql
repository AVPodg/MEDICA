CREATE TABLE IF NOT EXISTS schema_migrations (
    version bigint PRIMARY KEY,
    filename text NOT NULL,
    applied_at timestamptz NOT NULL DEFAULT now()
);

CREATE OR REPLACE FUNCTION pg_temp.execute_migration_body(script text)
RETURNS void
LANGUAGE plpgsql AS $$
BEGIN
    EXECUTE script;
END;
$$;
