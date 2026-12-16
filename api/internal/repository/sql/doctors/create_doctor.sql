INSERT INTO doctor (full_name, license_number, specialty_id, is_active)
  VALUES ($1, $2, $3, $4)
  RETURNING doctor_id
