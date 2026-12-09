BEGIN;

DROP TRIGGER prescription_audit_change ON public.prescription;
DROP TRIGGER appointment_audit_change ON public.appointment;
DROP FUNCTION public.audit_row_change();
DROP TABLE public.audit_log;

COMMIT;
