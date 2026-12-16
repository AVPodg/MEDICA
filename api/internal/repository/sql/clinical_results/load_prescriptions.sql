SELECT appointment_id, medication_name, single_dose, dose_unit,
               times_per_day, duration_days, COALESCE(instructions, '')
        FROM prescription
        WHERE appointment_id = ANY($1)
        ORDER BY appointment_id, prescription_id
