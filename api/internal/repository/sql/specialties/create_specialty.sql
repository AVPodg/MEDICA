INSERT INTO specialty (name)
  VALUES ($1)
  RETURNING specialty_id
