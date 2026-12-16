SELECT count(*) FROM diagnosis
  WHERE ($1::text IS NULL OR code = $1)
    AND name ILIKE $2
