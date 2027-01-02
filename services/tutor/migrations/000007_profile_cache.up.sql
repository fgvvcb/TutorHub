BEGIN;

ALTER TABLE tutor_cache_version ADD COLUMN catalog_version bigint NOT NULL DEFAULT 1;

CREATE OR REPLACE FUNCTION invalidate_tutor_cache()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
BEGIN
    UPDATE tutor_cache_version
    SET version = version + 1,
        catalog_version = catalog_version + CASE
            WHEN TG_TABLE_NAME = 'subjects' OR TG_OP = 'TRUNCATE' THEN 1 ELSE 0
        END
    WHERE id = 1;
    RETURN NULL;
END;
$$;

COMMIT;
