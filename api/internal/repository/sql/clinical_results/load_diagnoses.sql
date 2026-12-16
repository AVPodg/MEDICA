SELECT appointment_id, diagnosis_id, is_primary, COALESCE(notes, '')
        FROM appointment_diagnosis
        WHERE appointment_id = ANY($1)
        ORDER BY appointment_id, diagnosis_id
