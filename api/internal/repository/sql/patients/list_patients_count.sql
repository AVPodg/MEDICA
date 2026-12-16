SELECT count(*) FROM patient
  WHERE ($1::text IS NULL OR medical_record_number = $1)
    AND full_name ILIKE $2
