package runner

import _ "embed"

//go:embed sql/access_function_exists.sql
var sqlAccessFunctionExists string

//go:embed sql/configure_access.sql
var sqlConfigureAccess string

//go:embed sql/configure_role.sql
var sqlConfigureRole string

//go:embed sql/execute_migration.sql
var sqlExecuteMigration string

//go:embed sql/lock_migrations.sql
var sqlLockMigrations string

//go:embed sql/record_version.sql
var sqlRecordVersion string

//go:embed sql/unlock_migrations.sql
var sqlUnlockMigrations string

//go:embed sql/version_applied.sql
var sqlVersionApplied string
