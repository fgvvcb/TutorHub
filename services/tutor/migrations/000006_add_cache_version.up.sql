CREATE TABLE tutor_cache_version (
    id SMALLINT PRIMARY KEY DEFAULT 1,
    version BIGINT NOT NULL DEFAULT 1,

    CONSTRAINT tutor_cache_version_singleton
        CHECK (id = 1),

    CONSTRAINT tutor_cache_version_positive
        CHECK (version > 0)
);

INSERT INTO tutor_cache_version (id, version)
VALUES (1, 1);

CREATE FUNCTION invalidate_tutor_cache()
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

CREATE TRIGGER tutor_profiles_cache_invalidation
AFTER INSERT OR UPDATE OR DELETE OR TRUNCATE
ON tutor_profiles
FOR EACH STATEMENT
EXECUTE FUNCTION invalidate_tutor_cache();

CREATE TRIGGER tutor_subjects_cache_invalidation
AFTER INSERT OR UPDATE OR DELETE OR TRUNCATE
ON tutor_subjects
FOR EACH STATEMENT
EXECUTE FUNCTION invalidate_tutor_cache();

CREATE TRIGGER subjects_cache_invalidation
AFTER INSERT OR UPDATE OR DELETE OR TRUNCATE
ON subjects
FOR EACH STATEMENT
EXECUTE FUNCTION invalidate_tutor_cache();