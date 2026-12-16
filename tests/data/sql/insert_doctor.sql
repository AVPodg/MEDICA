INSERT INTO doctor(specialty_id,license_number,full_name,is_active) VALUES ($1,$2,$3,$4) RETURNING doctor_id;
