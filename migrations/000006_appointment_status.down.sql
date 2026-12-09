BEGIN;
DROP TRIGGER appointment_check_status_transition ON appointment;
DROP FUNCTION check_appointment_status_transition();
COMMIT;
