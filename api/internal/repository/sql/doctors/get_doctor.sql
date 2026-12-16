SELECT
    doctor_id,
    full_name,
    license_number,
    specialty_id,
    is_active
  FROM doctor
  WHERE doctor_id = $1
