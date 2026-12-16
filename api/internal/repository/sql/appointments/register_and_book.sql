-- The patient is new. Use the same doctor key as book.sql.
WITH doctor_lock AS MATERIALIZED (
    SELECT $5::bigint AS doctor_id, pg_advisory_xact_lock($5::bigint)
)
SELECT patient_id, appointment_id
  FROM doctor_lock
 CROSS JOIN LATERAL register_and_book($1, $2, $3, $4, doctor_id, $6, $7, $8)
