UPDATE patient
  SET medical_record_number = COALESCE($1, medical_record_number),
      full_name = COALESCE($2, full_name),
      birth_date = COALESCE($3, birth_date),
      phone = COALESCE($4, phone)
  WHERE patient_id = $5
  RETURNING
    patient_id,
    medical_record_number,
    full_name,
    birth_date,
    COALESCE(phone, '')
