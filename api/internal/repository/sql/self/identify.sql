SELECT patient_id, medical_record_number, full_name, birth_date, COALESCE(phone, '')
FROM patient
WHERE medical_record_number = $1 AND birth_date = $2
