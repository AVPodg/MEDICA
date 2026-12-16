SELECT
    specialty_id,
    name
  FROM specialty
  WHERE name ILIKE $1
  ORDER BY {{order}}
  LIMIT $2 OFFSET $3
