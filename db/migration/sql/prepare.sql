CREATE OR REPLACE FUNCTION pg_temp.execute_migration_body(script text)
RETURNS void
LANGUAGE plpgsql AS $$
BEGIN
    EXECUTE script;
END;
$$;
