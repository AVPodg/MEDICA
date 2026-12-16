INSERT INTO patient (medical_record_number, full_name, birth_date, phone)
  VALUES ($1, $2, $3, $4)
  RETURNING patient_id
