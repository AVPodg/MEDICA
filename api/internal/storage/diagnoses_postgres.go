package storage

import (
	"context"

	"github.com/AVPodg/MEDICA/api/internal/directory"
	"github.com/AVPodg/MEDICA/api/internal/model"
)

func scanDiagnosis(row rowScanner) (directory.Diagnosis, error) {
	var diagnosis directory.Diagnosis
	err := row.Scan(
		&diagnosis.ID,
		&diagnosis.Code,
		&diagnosis.Name,
	)
	return diagnosis, databaseError(err, false)
}

func (store *PostgresStore) GetDiagnosis(ctx context.Context, id int64) (directory.Diagnosis, error) {
	const query = `
  SELECT
    diagnosis_id,
    code,
    name
  FROM diagnosis
  WHERE diagnosis_id = $1`
	return scanDiagnosis(store.database.QueryRowContext(
		ctx,
		query,
		id,
	))
}

func (store *PostgresStore) ListDiagnoses(ctx context.Context, options model.ListOptions) (model.Page[directory.Diagnosis], error) {
	query := `
  SELECT
    diagnosis_id,
    code,
    name
  FROM diagnosis
  WHERE ($1::text IS NULL OR code = $1)
    AND name ILIKE $2
  ORDER BY ` + sqlOrder(options.Sort, directory.DiagnosesSorts) + `
  LIMIT $3 OFFSET $4`
	const countQuery = `
  SELECT count(*) FROM diagnosis
  WHERE ($1::text IS NULL OR code = $1)
    AND name ILIKE $2`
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

func (store *PostgresStore) CreateDiagnosis(ctx context.Context, diagnosis directory.Diagnosis) (int64, error) {
	const query = `
  INSERT INTO diagnosis (code, name)
  VALUES ($1, $2)
  RETURNING diagnosis_id`
	var id int64
	err := store.database.QueryRowContext(
		ctx,
		query,
		diagnosis.Code,
		diagnosis.Name,
	).Scan(&id)
	return id, databaseError(err, false)
}

func (store *PostgresStore) UpdateDiagnosis(ctx context.Context, id int64, input directory.DiagnosisInput) (directory.Diagnosis, error) {
	const query = `
  UPDATE diagnosis
  SET code = COALESCE($1, code),
      name = COALESCE($2, name)
  WHERE diagnosis_id = $3
  RETURNING
    diagnosis_id,
    code,
    name`
	return scanDiagnosis(store.database.QueryRowContext(
		ctx,
		query,
		input.Code,
		input.Name,
		id,
	))
}

func (store *PostgresStore) DeleteDiagnosis(ctx context.Context, id int64) error {
	const query = `DELETE FROM diagnosis WHERE diagnosis_id = $1`
	return store.deleteRecord(ctx, query, id)
}
