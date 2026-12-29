DROP TRIGGER tutor_profiles_cache_invalidation
ON tutor_profiles;

DROP TRIGGER tutor_subjects_cache_invalidation
ON tutor_subjects;

DROP TRIGGER subjects_cache_invalidation
ON subjects;

DROP FUNCTION invalidate_tutor_cache();

DROP TABLE tutor_cache_version;