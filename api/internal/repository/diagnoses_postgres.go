package repository

import (
	"context"
	"strings"

	"github.com/AVPodg/MEDICA/api/internal/model"
)

func scanDiagnosis(row rowScanner) (model.Diagnosis, error) {
	var diagnosis model.Diagnosis
	err := row.Scan(
		&diagnosis.ID,
		&diagnosis.Code,
		&diagnosis.Name,
	)
	return diagnosis, databaseError(err, false)
}

func (store *PostgresStore) GetDiagnosis(ctx context.Context, id int64) (output model.Diagnosis, returnedErr error) {
	defer func() { returnedErr = databaseError(returnedErr, false) }()
	query := sqlGetDiagnosis
	return scanDiagnosis(store.database.QueryRowContext(
		ctx,
		query,
		id,
	))
}

func (store *PostgresStore) ListDiagnoses(ctx context.Context, options model.ListOptions) (output model.Page[model.Diagnosis], returnedErr error) {
	defer func() { returnedErr = databaseError(returnedErr, false) }()
	query := strings.ReplaceAll(sqlListDiagnoses, "{{order}}", sqlOrder(options.Sort, diagnosesSorts))
	countQuery := sqlListDiagnosesCount
	return queryPage(
		ctx,
		store.database,
		query,
		countQuery,
		options,
		scanDiagnosis,
		options.Code, searchPattern(options.Search),
	)
}

func (store *PostgresStore) CreateDiagnosis(ctx context.Context, diagnosis model.Diagnosis) (output int64, returnedErr error) {
	defer func() { returnedErr = databaseError(returnedErr, false) }()
	query := sqlCreateDiagnosis
	var id int64
	err := store.database.QueryRowContext(
		ctx,
		query,
		diagnosis.Code,
		diagnosis.Name,
	).Scan(&id)
	return id, databaseError(err, false)
}

func (store *PostgresStore) UpdateDiagnosis(ctx context.Context, id int64, input model.DiagnosisInput) (output model.Diagnosis, returnedErr error) {
	defer func() { returnedErr = databaseError(returnedErr, false) }()
	query := sqlUpdateDiagnosis
	return scanDiagnosis(store.database.QueryRowContext(
		ctx,
		query,
		input.Code,
		input.Name,
		id,
	))
}

func (store *PostgresStore) DeleteDiagnosis(ctx context.Context, id int64) (returnedErr error) {
	defer func() { returnedErr = databaseError(returnedErr, true) }()
	query := sqlDeleteDiagnosis
	return store.deleteRecord(ctx, query, id)
}
