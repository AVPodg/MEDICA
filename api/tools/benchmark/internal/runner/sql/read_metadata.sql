SELECT current_database(), version(),
        (SELECT count(*) FROM appointment),
        (SELECT count(*) FROM appointment WHERE status = 'completed'),
        (SELECT count(*) FROM patient), (SELECT count(*) FROM prescription),
        current_setting('shared_buffers'), current_setting('work_mem')
