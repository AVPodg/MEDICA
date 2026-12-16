SELECT
        pg_relation_size('appointment_doctor_period_idx'),
        pg_relation_size('appointment_completed_period_idx'),
        pg_relation_size('weekly_workload_specialty_period_idx')
