SELECT
    patient_id,
    medical_record_number,
    full_name,
    birth_date,
    COALESCE(phone, '')
  FROM patient
  WHERE ($1::text IS NULL OR medical_record_number = $1)
    AND full_name ILIKE $2
  ORDER BY {{order}}
  LIMIT $3 OFFSET $4
