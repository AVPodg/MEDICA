\set ON_ERROR_STOP on
\getenv migration_user DB_MIGRATION_USER
\getenv migration_password DB_MIGRATION_PASSWORD
\getenv db_name POSTGRES_DB

BEGIN;
CREATE ROLE :"migration_user" LOGIN PASSWORD :'migration_password';
GRANT CONNECT ON DATABASE :"db_name" TO :"migration_user";
GRANT USAGE, CREATE ON SCHEMA public TO :"migration_user";
COMMIT;
