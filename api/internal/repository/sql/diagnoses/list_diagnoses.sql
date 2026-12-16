SELECT
    diagnosis_id,
    code,
    name
  FROM diagnosis
  WHERE ($1::text IS NULL OR code = $1)
    AND name ILIKE $2
  ORDER BY {{order}}
  LIMIT $3 OFFSET $4
