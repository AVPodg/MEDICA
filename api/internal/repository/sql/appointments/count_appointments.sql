SELECT count(*) FROM appointment
  WHERE ($1::bigint IS NULL OR patient_id = $1)
    AND ($2::bigint IS NULL OR doctor_id = $2)
    AND ($3 = '' OR status = $3)
    AND ($4::timestamptz IS NULL OR scheduled_at >= $4)
    AND ($5::timestamptz IS NULL OR scheduled_at < $5)
