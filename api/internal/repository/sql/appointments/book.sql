-- Serialize competing inserts before the two GiST exclusion checks.
-- Acquire doctor (positive ID) before patient (negative ID) in every session.
WITH doctor_lock AS MATERIALIZED (
    SELECT pg_advisory_xact_lock($2::bigint)
), patient_lock AS MATERIALIZED (
    SELECT pg_advisory_xact_lock(-($1::bigint)) FROM doctor_lock
)
SELECT book($1, $2, $3, $4, $5) FROM patient_lock
