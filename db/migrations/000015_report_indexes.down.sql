BEGIN;

DROP INDEX weekly_workload_specialty_period_idx;
DROP INDEX appointment_completed_period_idx;
DROP INDEX appointment_doctor_period_idx;

COMMIT;
