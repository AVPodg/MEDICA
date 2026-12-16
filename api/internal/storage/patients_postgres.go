package storage

import (
	"context"

	"github.com/AVPodg/MEDICA/api/internal/directory"
	"github.com/AVPodg/MEDICA/api/internal/model"
)

func scanPatient(row rowScanner) (directory.Patient, error) {
	var patient directory.Patient
	err := row.Scan(
		&patient.ID,
		&patient.RecordNumber,
		&patient.FullName,
		&patient.BirthDate,
		&patient.Phone,
	)
	return patient, databaseError(err, false)
}

func (store *PostgresStore) GetPatient(ctx context.Context, id int64) (directory.Patient, error) {
	const query = `
  SELECT
    patient_id,
    medical_record_number,
    full_name,
    to_char(birth_date, 'YYYY-MM-DD'),
    COALESCE(phone, '')
  FROM patient
  WHERE patient_id = $1`
	return scanPatient(store.database.QueryRowContext(
		ctx,
		query,
		id,
	))
}

func (store *PostgresStore) ListPatients(ctx context.Context, options model.ListOptions) (model.Page[directory.Patient], error) {
	query := `
  SELECT
    patient_id,
    medical_record_number,
    full_name,
    to_char(birth_date, 'YYYY-MM-DD'),
    COALESCE(phone, '')
  FROM patient
  WHERE ($1::text IS NULL OR medical_record_number = $1)
    AND full_name ILIKE $2
  ORDER BY ` + sqlOrder(options.Sort, directory.PatientsSorts) + `
  LIMIT $3 OFFSET $4`
	const countQuery = `
  SELECT count(*) FROM patient
  WHERE ($1::text IS NULL OR medical_record_number = $1)
    AND full_name ILIKE $2`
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

func (store *PostgresStore) CreatePatient(ctx context.Context, patient directory.Patient) (int64, error) {
	const query = `
  INSERT INTO patient (medical_record_number, full_name, birth_date, phone)
  VALUES ($1, $2, $3, $4)
  RETURNING patient_id`
	var id int64
	err := store.database.QueryRowContext(
		ctx,
		query,
		patient.RecordNumber,
		patient.FullName,
		patient.BirthDate,
		patient.Phone,
	).Scan(&id)
	return id, databaseError(err, false)
}

func (store *PostgresStore) UpdatePatient(ctx context.Context, id int64, input directory.PatientInput) (directory.Patient, error) {
	const query = `
  UPDATE patient
  SET medical_record_number = COALESCE($1, medical_record_number),
      full_name = COALESCE($2, full_name),
      birth_date = COALESCE($3, birth_date),
      phone = COALESCE($4, phone)
  WHERE patient_id = $5
  RETURNING
    patient_id,
    medical_record_number,
    full_name,
    to_char(birth_date, 'YYYY-MM-DD'),
    COALESCE(phone, '')`
	return scanPatient(store.database.QueryRowContext(
		ctx,
		query,
		input.RecordNumber,
		input.FullName,
		input.BirthDate,
		input.Phone,
		id,
	))
}

func (store *PostgresStore) DeletePatient(ctx context.Context, id int64) error {
	const query = `DELETE FROM patient WHERE patient_id = $1`
	return store.deleteRecord(ctx, query, id)
}
