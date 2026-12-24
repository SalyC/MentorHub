ALTER TABLE submissions
    DROP CONSTRAINT IF EXISTS submissions_score_nonnegative;

ALTER TABLE assignments
    DROP CONSTRAINT IF EXISTS assignments_max_score_positive;

ALTER TABLE users
    DROP COLUMN IF EXISTS telegram_link_expires_at;
