CREATE FUNCTION fail_last_prescription() RETURNS trigger LANGUAGE plpgsql AS $$
   BEGIN
    IF NEW.medication_name='FAIL' THEN RAISE EXCEPTION 'controlled failure' USING ERRCODE='23514'; END IF;
    RETURN NEW;
   END; $$;
   CREATE TRIGGER fail_last BEFORE INSERT ON prescription FOR EACH ROW EXECUTE FUNCTION fail_last_prescription();
