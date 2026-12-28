CREATE TABLE tutor_profiles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    user_id UUID NOT NULL,

    display_name VARCHAR(120) NOT NULL,
    headline VARCHAR(200) NOT NULL,
    bio TEXT NOT NULL,

    experience_years SMALLINT NOT NULL,

    timezone VARCHAR(64) NOT NULL,
    city VARCHAR(120),

    online_enabled BOOLEAN NOT NULL DEFAULT TRUE,
    offline_enabled BOOLEAN NOT NULL DEFAULT FALSE,

    status VARCHAR(20) NOT NULL DEFAULT 'PUBLISHED',

    rating NUMERIC(3, 2) NOT NULL DEFAULT 0,
    reviews_count INTEGER NOT NULL DEFAULT 0,

    version BIGINT NOT NULL DEFAULT 1,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT tutor_profiles_user_id_key
        UNIQUE (user_id),

    CONSTRAINT tutor_profiles_experience_check
        CHECK (experience_years BETWEEN 0 AND 80),

    CONSTRAINT tutor_profiles_status_check
        CHECK (status IN ('PUBLISHED', 'HIDDEN')),

    CONSTRAINT tutor_profiles_format_check
        CHECK (online_enabled OR offline_enabled),

    CONSTRAINT tutor_profiles_city_check
        CHECK (
            NOT offline_enabled
            OR NULLIF(BTRIM(city), '') IS NOT NULL
        ),

    CONSTRAINT tutor_profiles_rating_check
        CHECK (rating BETWEEN 0 AND 5),

    CONSTRAINT tutor_profiles_reviews_count_check
        CHECK (reviews_count >= 0),

    CONSTRAINT tutor_profiles_version_check
        CHECK (version > 0),

    CONSTRAINT tutor_profiles_bio_check
        CHECK (char_length(bio) BETWEEN 1 AND 5000)
);