package storage

import (
	"context"

	"github.com/AVPodg/MEDICA/api/internal/directory"
	"github.com/AVPodg/MEDICA/api/internal/model"
)

func scanDoctor(row rowScanner) (directory.Doctor, error) {
	var doctor directory.Doctor
	err := row.Scan(
		&doctor.ID,
		&doctor.FullName,
		&doctor.LicenseNumber,
		&doctor.SpecialtyID,
		&doctor.Active,
	)
	return doctor, databaseError(err, false)
}

func (store *PostgresStore) GetDoctor(ctx context.Context, id int64) (directory.Doctor, error) {
	const query = `
  SELECT
    doctor_id,
    full_name,
    license_number,
    specialty_id,
    is_active
  FROM doctor
  WHERE doctor_id = $1`
	return scanDoctor(store.database.QueryRowContext(
		ctx,
		query,
		id,
	))
}

func (store *PostgresStore) ListDoctors(ctx context.Context, options model.ListOptions) (model.Page[directory.Doctor], error) {
	if options.SpecialtyID != nil {
		if _, err := store.GetSpecialty(ctx, *options.SpecialtyID); err != nil {
			return model.Page[directory.Doctor]{}, err
		}
	}
	query := `
  SELECT
    doctor_id,
    full_name,
    license_number,
    specialty_id,
    is_active
  FROM doctor
  WHERE ($1::bigint IS NULL OR specialty_id = $1)
    AND ($2::boolean IS NULL OR is_active = $2)
    AND full_name ILIKE $3
  ORDER BY ` + sqlOrder(options.Sort, directory.DoctorsSorts) + `
  LIMIT $4 OFFSET $5`
	const countQuery = `
  SELECT count(*) FROM doctor
  WHERE ($1::bigint IS NULL OR specialty_id = $1)
    AND ($2::boolean IS NULL OR is_active = $2)
    AND full_name ILIKE $3`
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

func (store *PostgresStore) CreateDoctor(ctx context.Context, doctor directory.Doctor) (int64, error) {
	const query = `
  INSERT INTO doctor (full_name, license_number, specialty_id, is_active)
  VALUES ($1, $2, $3, $4)
  RETURNING doctor_id`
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

func (store *PostgresStore) UpdateDoctor(ctx context.Context, id int64, input directory.DoctorInput) (directory.Doctor, error) {
	const query = `
  UPDATE doctor
  SET full_name = COALESCE($1, full_name),
      license_number = COALESCE($2, license_number),
      specialty_id = COALESCE($3, specialty_id),
      is_active = COALESCE($4, is_active)
  WHERE doctor_id = $5
  RETURNING
    doctor_id,
    full_name,
    license_number,
    specialty_id,
    is_active`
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

func (store *PostgresStore) DeleteDoctor(ctx context.Context, id int64) error {
	const query = `DELETE FROM doctor WHERE doctor_id = $1`
	return store.deleteRecord(ctx, query, id)
}
