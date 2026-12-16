SET LOCAL search_path = public, pg_catalog;
        SET LOCAL lock_timeout = '5s'; SET LOCAL statement_timeout = '60s';
        LOCK TABLE specialty, patient, doctor, diagnosis, appointment, appointment_diagnosis, prescription IN ACCESS EXCLUSIVE MODE
