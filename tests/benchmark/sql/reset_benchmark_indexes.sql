DROP INDEX IF EXISTS appointment_doctor_period_idx;
        DROP INDEX IF EXISTS appointment_completed_period_idx;
        DROP INDEX IF EXISTS weekly_workload_specialty_period_idx;
        ANALYZE appointment; ANALYZE doctor; ANALYZE patient; ANALYZE diagnosis;
        ANALYZE appointment_diagnosis; ANALYZE weekly_doctor_workload;
