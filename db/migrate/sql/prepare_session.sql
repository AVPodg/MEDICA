CREATE TABLE IF NOT EXISTS schema_migrations (
    version bigint PRIMARY KEY,
    filename text NOT NULL,
    applied_at timestamptz NOT NULL DEFAULT now()
);
