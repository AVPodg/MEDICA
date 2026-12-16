INSERT INTO diagnosis (code, name)
  VALUES ($1, $2)
  RETURNING diagnosis_id
