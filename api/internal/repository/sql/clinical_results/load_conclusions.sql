SELECT appointment_id, conclusion_text
        FROM medical_conclusion
        WHERE appointment_id = ANY($1)
