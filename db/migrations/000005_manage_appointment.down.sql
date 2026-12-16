BEGIN;

DROP FUNCTION cancel(bigint);
DROP FUNCTION reschedule(bigint, timestamptz, integer);

COMMIT;
