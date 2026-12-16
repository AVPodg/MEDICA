package repository

import (
	"context"
	"strings"

	"github.com/AVPodg/MEDICA/api/internal/model"
)

func scanDoctor(row rowScanner) (model.Doctor, error) {
	var doctor model.Doctor
	err := row.Scan(
		&doctor.ID,
		&doctor.FullName,
		&doctor.LicenseNumber,
		&doctor.SpecialtyID,
		&doctor.Active,
	)
	return doctor, databaseError(err, false)
}

func (store *PostgresStore) GetDoctor(ctx context.Context, id int64) (output model.Doctor, returnedErr error) {
	defer func() { returnedErr = databaseError(returnedErr, false) }()
	query := sqlGetDoctor
	return scanDoctor(store.database.QueryRowContext(
		ctx,
		query,
		id,
	))
}

func (store *PostgresStore) ListDoctors(ctx context.Context, options model.ListOptions) (output model.Page[model.Doctor], returnedErr error) {
	defer func() { returnedErr = databaseError(returnedErr, false) }()
	if options.SpecialtyID != nil {
		if _, err := store.GetSpecialty(ctx, *options.SpecialtyID); err != nil {
			return model.Page[model.Doctor]{}, err
		}
	}
	query := strings.ReplaceAll(sqlListDoctors, "{{order}}", sqlOrder(options.Sort, doctorsSorts))
	countQuery := sqlListDoctorsCount
	return queryPage(
		ctx,
		store.database,
		query,
		countQuery,
		options,
		scanDoctor,
		options.SpecialtyID, options.Active, searchPattern(options.Search),
	)
}

func (store *PostgresStore) CreateDoctor(ctx context.Context, doctor model.Doctor) (output int64, returnedErr error) {
	defer func() { returnedErr = databaseError(returnedErr, false) }()
	query := sqlCreateDoctor
	var id int64
	err := store.database.QueryRowContext(
		ctx,
		query,
		doctor.FullName,
		doctor.LicenseNumber,
		doctor.SpecialtyID,
		doctor.Active,
	).Scan(&id)
	return id, databaseError(err, false)
}

func (store *PostgresStore) UpdateDoctor(ctx context.Context, id int64, input model.DoctorInput) (output model.Doctor, returnedErr error) {
	defer func() { returnedErr = databaseError(returnedErr, false) }()
	query := sqlUpdateDoctor
	return scanDoctor(store.database.QueryRowContext(
		ctx,
		query,
		input.FullName,
		input.LicenseNumber,
		input.SpecialtyID,
		input.Active,
		id,
	))
}

func (store *PostgresStore) DeleteDoctor(ctx context.Context, id int64) (returnedErr error) {
	defer func() { returnedErr = databaseError(returnedErr, true) }()
	query := sqlDeleteDoctor
	return store.deleteRecord(ctx, query, id)
}
