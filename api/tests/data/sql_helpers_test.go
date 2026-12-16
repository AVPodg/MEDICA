package data

import _ "embed"

//go:embed sql/counts.sql
var sqlCounts string

//go:embed sql/insert_specialty.sql
var sqlInsertSpecialty string

//go:embed sql/insert_doctor.sql
var sqlInsertDoctor string

//go:embed sql/insert_patient.sql
var sqlInsertPatient string

//go:embed sql/insert_diagnosis.sql
var sqlInsertDiagnosis string

//go:embed sql/book.sql
var sqlBook string

//go:embed sql/close_visit.sql
var sqlCloseVisit string

//go:embed sql/cancel.sql
var sqlCancel string

//go:embed sql/refresh_workload.sql
var sqlRefreshWorkload string
