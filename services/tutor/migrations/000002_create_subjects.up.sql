CREATE TABLE subjects (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    slug VARCHAR(100) NOT NULL UNIQUE,
    name VARCHAR(200) NOT NULL UNIQUE,

    is_active BOOLEAN NOT NULL DEFAULT TRUE,

    CONSTRAINT subjects_slug_check
        CHECK (BTRIM(slug) <> ''),

    CONSTRAINT subjects_name_check
        CHECK (BTRIM(name) <> '')
);