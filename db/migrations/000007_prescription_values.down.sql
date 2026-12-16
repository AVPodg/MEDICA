BEGIN;

ALTER TABLE prescription
    DROP CONSTRAINT prescription_medication_not_blank,
    DROP CONSTRAINT prescription_dose_unit_not_blank,
    DROP CONSTRAINT prescription_dose_positive_ck,
    ADD CONSTRAINT prescription_medication_not_blank CHECK (length(btrim(medication_name)) > 0),
    ADD CONSTRAINT prescription_dose_unit_not_blank CHECK (length(btrim(dose_unit)) > 0),
    ADD CONSTRAINT prescription_dose_positive_ck CHECK (single_dose > 0);

COMMIT;
