package repository

import (
	"context"
	"strings"
	"time"

	"github.com/AVPodg/MEDICA/api/internal/model"
)

func scanPatient(row rowScanner) (model.Patient, error) {
	var patient model.Patient
	var birthDate time.Time
	err := row.Scan(
		&patient.ID,
		&patient.RecordNumber,
		&patient.FullName,
		&birthDate,
		&patient.Phone,
	)
	if err == nil {
		patient.BirthDate = model.DateFromTime(birthDate)
	}
	return patient, databaseError(err, false)
}

func (store *PostgresStore) GetPatient(ctx context.Context, id int64) (output model.Patient, returnedErr error) {
	defer func() { returnedErr = databaseError(returnedErr, false) }()
	query := sqlGetPatient
	return scanPatient(store.database.QueryRowContext(
		ctx,
		query,
		id,
	))
}

func (store *PostgresStore) ListPatients(ctx context.Context, options model.ListOptions) (output model.Page[model.Patient], returnedErr error) {
	defer func() { returnedErr = databaseError(returnedErr, false) }()
	query := strings.ReplaceAll(sqlListPatients, "{{order}}", sqlOrder(options.Sort, patientsSorts))
	countQuery := sqlListPatientsCount
	return queryPage(
		ctx,
		store.database,
		query,
		countQuery,
		options,
		scanPatient,
		options.RecordNumber, searchPattern(options.Search),
	)
}

func (store *PostgresStore) CreatePatient(ctx context.Context, patient model.Patient) (output int64, returnedErr error) {
	defer func() { returnedErr = databaseError(returnedErr, false) }()
	query := sqlCreatePatient
	var id int64
	err := store.database.QueryRowContext(
		ctx,
		query,
		patient.RecordNumber,
		patient.FullName,
		patient.BirthDate.Time(),
		patient.Phone,
	).Scan(&id)
	return id, databaseError(err, false)
}

func (store *PostgresStore) UpdatePatient(ctx context.Context, id int64, input model.PatientInput) (output model.Patient, returnedErr error) {
	defer func() { returnedErr = databaseError(returnedErr, false) }()
	query := sqlUpdatePatient
	return scanPatient(store.database.QueryRowContext(
		ctx,
		query,
		input.RecordNumber,
		input.FullName,
		dateParameter(input.BirthDate),
		input.Phone,
		id,
	))
}

func (store *PostgresStore) DeletePatient(ctx context.Context, id int64) (returnedErr error) {
	defer func() { returnedErr = databaseError(returnedErr, true) }()
	query := sqlDeletePatient
	return store.deleteRecord(ctx, query, id)
}

func dateParameter(date *model.Date) any {
	if date == nil {
		return nil
	}
	return date.Time()
}
