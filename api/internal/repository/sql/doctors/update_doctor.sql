UPDATE doctor
  SET full_name = COALESCE($1, full_name),
      license_number = COALESCE($2, license_number),
      specialty_id = COALESCE($3, specialty_id),
      is_active = COALESCE($4, is_active)
  WHERE doctor_id = $5
  RETURNING
    doctor_id,
    full_name,
    license_number,
    specialty_id,
    is_active
