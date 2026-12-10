BEGIN;

CREATE INDEX appointment_doctor_period_idx
    ON appointment (doctor_id, scheduled_at, appointment_id);

CREATE INDEX appointment_completed_period_idx
    ON appointment (scheduled_at, doctor_id, appointment_id)
    WHERE status = 'completed';

CREATE INDEX weekly_workload_specialty_period_idx
    ON weekly_doctor_workload (specialty_id, week_start, workload_rank, doctor_id);

COMMIT;
