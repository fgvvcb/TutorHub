BEGIN;

CREATE OR REPLACE FUNCTION invalidate_tutor_cache()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
BEGIN
    UPDATE tutor_cache_version
    SET version = version + 1
    WHERE id = 1;
    RETURN NULL;
END;
$$;

ALTER TABLE tutor_cache_version DROP COLUMN catalog_version;

COMMIT;
