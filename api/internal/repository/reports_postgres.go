package repository

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"
	"strconv"
	"strings"
	"time"

	"github.com/AVPodg/MEDICA/api/internal/model"
)

var reportPagination = map[int]string{
	0: sqlPageReport, 1: sqlPageReport1, 3: sqlPageReport3, 4: sqlPageReport4,
}

type PostgresReports struct {
	database *sql.DB
	queries  map[model.ReportName]string
}

func NewPostgresReports(database *sql.DB, files fs.FS) (*PostgresReports, error) {
	source := &PostgresReports{database: database, queries: map[model.ReportName]string{}}
	for name, definition := range reportDefinitions {
		content, err := fs.ReadFile(files, definition.File)
		if err != nil {
			return nil, fmt.Errorf("load report %s: %w", name, err)
		}
		source.queries[name] = strings.TrimSuffix(strings.TrimSpace(string(content)), ";")
	}
	return source, nil
}

func reportArguments(request model.ReportRequest) []any {
	switch request.Name {
	case model.ReportDoctorSchedule:
		return []any{request.DoctorID, request.From.UTC(), request.To.UTC()}
	case model.ReportPatientHistory:
		return []any{request.PatientID}
	case model.ReportWithoutBooking:
		return []any{request.AsOf.UTC()}
	case model.ReportWithoutConclusion:
		return nil
	case model.ReportFrequentDiagnoses:
		return []any{request.SpecialtyID, request.From.UTC(), request.To.UTC(), request.Minimum}
	case model.ReportPrescriptions:
		return []any{request.SpecialtyID, request.From.UTC(), request.To.UTC(), request.Medication}
	case model.ReportWeeklyWorkload:
		return []any{request.SpecialtyID, request.From.UTC(), request.To.UTC()}
	case model.ReportMonthlyDiagnoses:
		return []any{request.SpecialtyID, request.From.UTC(), request.To.UTC()}
	}
	return nil
}

func (source *PostgresReports) QueryReport(ctx context.Context, request model.ReportRequest) (output model.Report, returnedErr error) {
	defer func() { returnedErr = databaseError(returnedErr, false) }()
	definition, exists := reportDefinitions[request.Name]
	if !exists {
		return model.Report{}, model.ErrNotFound
	}
	report := model.Report{Columns: definition.Columns, Rows: [][]any{}, Limit: request.Limit, Offset: request.Offset}
	transaction, err := source.database.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return report, err
	}
	defer transaction.Rollback()
	if request.PatientID > 0 {
		if err := requireRecord(ctx, transaction, sqlPatientExists, request.PatientID); err != nil {
			return report, err
		}
	}
	if request.DoctorID > 0 {
		if err := requireRecord(ctx, transaction, sqlDoctorExists, request.DoctorID); err != nil {
			return report, err
		}
	}
	if request.SpecialtyID > 0 {
		if err := requireRecord(ctx, transaction, sqlSpecialtyExists, request.SpecialtyID); err != nil {
			return report, err
		}
	}
	query := source.queries[request.Name]
	arguments := reportArguments(request)
	err = transaction.QueryRowContext(ctx, strings.ReplaceAll(sqlCountReport, "{{query}}", query), arguments...).Scan(&report.Total)
	if err != nil {
		return report, err
	}
	// Каждый отчёт уже содержит собственный детерминированный ORDER BY.
	paging, ok := reportPagination[len(arguments)]
	if !ok {
		return report, fmt.Errorf("unsupported report argument count: %d", len(arguments))
	}
	pageQuery := query + "\n" + paging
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
			return model.DateFromTime(value), nil
		}
		return value.UTC(), nil
	default:
		return value, nil
	}
}
