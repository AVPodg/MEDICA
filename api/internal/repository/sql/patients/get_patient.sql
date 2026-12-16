SELECT
    patient_id,
    medical_record_number,
    full_name,
    birth_date,
    COALESCE(phone, '')
  FROM patient
  WHERE patient_id = $1
