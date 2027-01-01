CREATE FUNCTION lock_availability_exception_owner()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
DECLARE
    owner_id UUID;
BEGIN
    IF TG_OP = 'DELETE' THEN
        owner_id := OLD.tutor_id;
    ELSE
        owner_id := NEW.tutor_id;
    END IF;

    PERFORM pg_advisory_xact_lock(
        hashtextextended(owner_id::text, 0)
    );

    IF TG_OP = 'DELETE' THEN
        RETURN OLD;
    END IF;

    RETURN NEW;
END;
$$;

CREATE TRIGGER availability_exceptions_owner_lock
BEFORE INSERT OR UPDATE OR DELETE
ON availability_exceptions
FOR EACH ROW
EXECUTE FUNCTION lock_availability_exception_owner();