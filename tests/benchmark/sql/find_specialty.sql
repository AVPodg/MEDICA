SELECT specialty_id FROM doctor JOIN appointment USING (doctor_id) ORDER BY doctor_id LIMIT 1
