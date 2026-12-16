SELECT
    specialty_id,
    name
  FROM specialty
  WHERE specialty_id = $1
