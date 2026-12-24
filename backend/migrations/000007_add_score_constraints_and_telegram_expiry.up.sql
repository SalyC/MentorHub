ALTER TABLE users
    ADD COLUMN IF NOT EXISTS telegram_link_expires_at TIMESTAMPTZ;

ALTER TABLE users
    ALTER COLUMN telegram_link_code TYPE VARCHAR(64);

ALTER TABLE assignments
    ADD CONSTRAINT assignments_max_score_positive CHECK (max_score > 0);

ALTER TABLE submissions
    ADD CONSTRAINT submissions_score_nonnegative
    CHECK (score IS NULL OR score >= 0) NOT VALID;
