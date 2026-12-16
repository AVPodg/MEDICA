SELECT EXISTS (SELECT FROM patient WHERE patient_id = $1)
