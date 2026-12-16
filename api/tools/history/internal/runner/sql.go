package runner

import _ "embed"

//go:embed sql/configure_role.sql
var sqlConfigureRole string

//go:embed sql/history_counts.sql
var sqlHistoryCounts string

//go:embed sql/lock_history.sql
var sqlLockHistory string

//go:embed sql/prepare_history_session.sql
var sqlPrepareHistorySession string

//go:embed sql/record_version.sql
var sqlRecordVersion string
