package main

import _ "embed"

//go:embed sql/explain.sql
var sqlExplain string

//go:embed sql/find_doctor.sql
var sqlFindDoctor string

//go:embed sql/find_specialty.sql
var sqlFindSpecialty string

//go:embed sql/find_patient.sql
var sqlFindPatient string

//go:embed sql/find_write_interval.sql
var sqlFindWriteInterval string

//go:embed sql/index_sizes.sql
var sqlIndexSizes string

//go:embed sql/insert_appointments.sql
var sqlInsertAppointments string

//go:embed sql/prepare_benchmark_session.sql
var sqlPrepareBenchmarkSession string

//go:embed sql/read_metadata.sql
var sqlReadMetadata string

//go:embed sql/reset_benchmark_indexes.sql
var sqlResetBenchmarkIndexes string

//go:embed sql/result_hash.sql
var sqlResultHash string

//go:embed sql/rollback_write.sql
var sqlRollbackWrite string

//go:embed sql/savepoint_write.sql
var sqlSavepointWrite string
