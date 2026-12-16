BEGIN;

DROP TRIGGER appointment_check_doctor_active ON appointment;
DROP FUNCTION check_appointment_doctor_active();
DROP FUNCTION book(bigint, bigint, timestamptz, integer, text);

COMMIT;
