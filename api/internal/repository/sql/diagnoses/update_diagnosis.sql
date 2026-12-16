UPDATE diagnosis
  SET code = COALESCE($1, code),
      name = COALESCE($2, name)
  WHERE diagnosis_id = $3
  RETURNING
    diagnosis_id,
    code,
    name
