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
  ORDER BY {{order}}
  LIMIT $4 OFFSET $5
