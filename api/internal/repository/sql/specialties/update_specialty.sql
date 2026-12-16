UPDATE specialty
  SET name = COALESCE($1, name)
  WHERE specialty_id = $2
  RETURNING
    specialty_id,
    name
