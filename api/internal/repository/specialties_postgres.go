package repository

import (
	"context"
	"strings"

	"github.com/AVPodg/MEDICA/api/internal/model"
)

func scanSpecialty(row rowScanner) (model.Specialty, error) {
	var specialty model.Specialty
	err := row.Scan(
		&specialty.ID,
		&specialty.Name,
	)
	return specialty, databaseError(err, false)
}

func (store *PostgresStore) GetSpecialty(ctx context.Context, id int64) (output model.Specialty, returnedErr error) {
	defer func() { returnedErr = databaseError(returnedErr, false) }()
	query := sqlGetSpecialty
	return scanSpecialty(store.database.QueryRowContext(
		ctx,
		query,
		id,
	))
}

func (store *PostgresStore) ListSpecialties(ctx context.Context, options model.ListOptions) (output model.Page[model.Specialty], returnedErr error) {
	defer func() { returnedErr = databaseError(returnedErr, false) }()
	query := strings.ReplaceAll(sqlListSpecialties, "{{order}}", sqlOrder(options.Sort, specialtiesSorts))
	countQuery := sqlListSpecialtiesCount
	return queryPage(
		ctx,
		store.database,
		query,
		countQuery,
		options,
		scanSpecialty,
		searchPattern(options.Search),
	)
}

func (store *PostgresStore) CreateSpecialty(ctx context.Context, specialty model.Specialty) (output int64, returnedErr error) {
	defer func() { returnedErr = databaseError(returnedErr, false) }()
	query := sqlCreateSpecialty
	var id int64
	err := store.database.QueryRowContext(
		ctx,
		query,
		specialty.Name,
	).Scan(&id)
	return id, databaseError(err, false)
}

func (store *PostgresStore) UpdateSpecialty(ctx context.Context, id int64, input model.SpecialtyInput) (output model.Specialty, returnedErr error) {
	defer func() { returnedErr = databaseError(returnedErr, false) }()
	query := sqlUpdateSpecialty
	return scanSpecialty(store.database.QueryRowContext(
		ctx,
		query,
		input.Name,
		id,
	))
}

func (store *PostgresStore) DeleteSpecialty(ctx context.Context, id int64) (returnedErr error) {
	defer func() { returnedErr = databaseError(returnedErr, true) }()
	query := sqlDeleteSpecialty
	return store.deleteRecord(ctx, query, id)
}
