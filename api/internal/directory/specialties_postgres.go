package directory

import "context"

func scanSpecialty(row rowScanner) (Specialty, error) {
	var specialty Specialty
	err := row.Scan(
		&specialty.ID,
		&specialty.Name,
	)
	return specialty, databaseError(err, false)
}

func (store *PostgresStore) GetSpecialty(ctx context.Context, id int64) (Specialty, error) {
	const query = `
  SELECT
    specialty_id,
    name
  FROM specialty
  WHERE specialty_id = $1`
	return scanSpecialty(store.database.QueryRowContext(
		ctx,
		query,
		id,
	))
}

func (store *PostgresStore) ListSpecialties(ctx context.Context, options ListOptions) (Page[Specialty], error) {
	query := `
  SELECT
    specialty_id,
    name
  FROM specialty
  WHERE name ILIKE $1
  ORDER BY ` + sqlOrder(options.Sort, specialtiesSorts) + `
  LIMIT $2 OFFSET $3`
	const countQuery = `
  SELECT count(*) FROM specialty
  WHERE name ILIKE $1`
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

func (store *PostgresStore) CreateSpecialty(ctx context.Context, specialty Specialty) (int64, error) {
	const query = `
  INSERT INTO specialty (name)
  VALUES ($1)
  RETURNING specialty_id`
	var id int64
	err := store.database.QueryRowContext(
		ctx,
		query,
		specialty.Name,
	).Scan(&id)
	return id, databaseError(err, false)
}

func (store *PostgresStore) UpdateSpecialty(ctx context.Context, id int64, input SpecialtyInput) (Specialty, error) {
	const query = `
  UPDATE specialty
  SET name = COALESCE($1, name)
  WHERE specialty_id = $2
  RETURNING
    specialty_id,
    name`
	return scanSpecialty(store.database.QueryRowContext(
		ctx,
		query,
		input.Name,
		id,
	))
}

func (store *PostgresStore) DeleteSpecialty(ctx context.Context, id int64) error {
	const query = `DELETE FROM specialty WHERE specialty_id = $1`
	return store.deleteRecord(ctx, query, id)
}
