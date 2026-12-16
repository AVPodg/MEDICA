INSERT INTO appointment (patient_id, doctor_id, scheduled_at, duration_minutes, complaint)
        SELECT $1, $2, $3::timestamptz + slot * interval '30 minutes',
               30, 'Stage09 write measurement'
        FROM generate_series(0, 99) AS slot RETURNING appointment_id
