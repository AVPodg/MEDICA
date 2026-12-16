package reports

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"
	"strconv"
	"strings"
	"time"

	"github.com/AVPodg/MEDICA/api/internal/model"
	"github.com/AVPodg/MEDICA/api/internal/postgres"
	"github.com/AVPodg/MEDICA/api/internal/validation"
)

type PostgresReports struct {
	database *sql.DB
	queries  map[string]string
}

func NewPostgresReports(database *sql.DB, files fs.FS) (*PostgresReports, error) {
	source := &PostgresReports{database: database, queries: map[string]string{}}
	for name, definition := range reportDefinitions {
		content, err := fs.ReadFile(files, definition.File)
		if err != nil {
			return nil, fmt.Errorf("load report %s: %w", name, err)
		}
		source.queries[name] = strings.TrimSuffix(strings.TrimSpace(string(content)), ";")
	}
	return source, nil
}

func reportArguments(request ReportRequest) []any {
	switch request.Name {
	case "doctor-schedule":
		return []any{request.DoctorID, request.From.UTC(), request.To.UTC()}
	case "patient-history":
		return []any{request.PatientID}
	case "without-booking":
		return []any{request.AsOf.UTC()}
	case "without-conclusion":
		return nil
	case "frequent-diagnoses":
		return []any{request.SpecialtyID, request.From.UTC(), request.To.UTC(), request.Minimum}
	case "prescriptions":
		return []any{request.SpecialtyID, request.From.UTC(), request.To.UTC(), request.Medication}
	case "weekly-workload":
		return []any{request.SpecialtyID, request.From.Format("2006-01-02"), request.To.Format("2006-01-02")}
	case "monthly-diagnoses":
		return []any{request.SpecialtyID, request.From.UTC(), request.To.UTC()}
	}
	return nil
}

func (source *PostgresReports) QueryReport(ctx context.Context, request ReportRequest) (Report, error) {
	definition, exists := reportDefinitions[request.Name]
	if !exists {
		return Report{}, model.ErrNotFound
	}
	report := Report{Columns: definition.Columns, Rows: [][]any{}, Limit: request.Limit, Offset: request.Offset}
	transaction, err := source.database.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return report, err
	}
	defer transaction.Rollback()
	if request.PatientID > 0 {
		if err := postgres.RequireRecord(ctx, transaction, "SELECT EXISTS (SELECT FROM patient WHERE patient_id = $1)", request.PatientID); err != nil {
			return report, err
		}
	}
	if request.DoctorID > 0 {
		if err := postgres.RequireRecord(ctx, transaction, "SELECT EXISTS (SELECT FROM doctor WHERE doctor_id = $1)", request.DoctorID); err != nil {
			return report, err
		}
	}
	if request.SpecialtyID > 0 {
		if err := postgres.RequireRecord(ctx, transaction, "SELECT EXISTS (SELECT FROM specialty WHERE specialty_id = $1)", request.SpecialtyID); err != nil {
			return report, err
		}
	}
	query := source.queries[request.Name]
	arguments := reportArguments(request)
	err = transaction.QueryRowContext(ctx, "SELECT count(*) FROM ("+query+") AS report", arguments...).Scan(&report.Total)
	if err != nil {
		return report, err
	}
	pageQuery := fmt.Sprintf("SELECT * FROM (%s) AS report ORDER BY %s LIMIT $%d OFFSET $%d", query, definition.Order, len(arguments)+1, len(arguments)+2)
	arguments = append(arguments, request.Limit, request.Offset)
	rows, err := transaction.QueryContext(ctx, pageQuery, arguments...)
	if err != nil {
		return report, err
	}
	defer rows.Close()
	types, err := rows.ColumnTypes()
	if err != nil {
		return report, err
	}
	if len(types) != len(report.Columns) {
		return report, fmt.Errorf("unexpected report column count")
	}
	for rows.Next() {
		values := make([]any, len(types))
		targets := make([]any, len(types))
		for index := range values {
			targets[index] = &values[index]
		}
		if err := rows.Scan(targets...); err != nil {
			return report, err
		}
		for index, value := range values {
			values[index], err = reportCell(value, types[index].DatabaseTypeName())
			if err != nil {
				return report, err
			}
		}
		report.Rows = append(report.Rows, values)
	}
	if err := rows.Err(); err != nil {
		return report, err
	}
	return report, transaction.Commit()
}

func reportCell(value any, databaseType string) (any, error) {
	switch value := value.(type) {
	case []byte:
		if databaseType == "NUMERIC" {
			return strconv.ParseFloat(string(value), 64)
		}
		return string(value), nil
	case time.Time:
		if databaseType == "DATE" {
			return value.Format("2006-01-02"), nil
		}
		return value.In(validation.Moscow).Format(time.RFC3339Nano), nil
	default:
		return value, nil
	}
}
