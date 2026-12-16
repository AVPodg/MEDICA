SELECT
    diagnosis_id,
    code,
    name
  FROM diagnosis
  WHERE diagnosis_id = $1
