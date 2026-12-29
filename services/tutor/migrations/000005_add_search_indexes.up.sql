CREATE INDEX idx_tutor_profiles_published_rating
    ON tutor_profiles (rating DESC, id DESC)
    WHERE status = 'PUBLISHED';

CREATE INDEX idx_tutor_subjects_tutor_price
    ON tutor_subjects (tutor_id, price_minor);