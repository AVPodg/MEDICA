BEGIN;

ALTER TABLE prescription
    DROP CONSTRAINT prescription_medication_not_blank,
    DROP CONSTRAINT prescription_dose_unit_not_blank,
    DROP CONSTRAINT prescription_dose_positive_ck,
    ADD CONSTRAINT prescription_medication_not_blank CHECK (medication_name ~ '[^[:space:]]'),
    ADD CONSTRAINT prescription_dose_unit_not_blank CHECK (dose_unit ~ '[^[:space:]]'),
    ADD CONSTRAINT prescription_dose_positive_ck CHECK (single_dose > 0 AND single_dose <> 'NaN'::numeric);

COMMIT;
