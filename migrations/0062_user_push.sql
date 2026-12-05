-- +goose Up
-- Web Push to users' own devices (Wera-Frontend#193): the in-app notices
-- (strong matches, closed postings, reminders, followed companies) also go
-- to the phones and computers a user turned notifications on for.
CREATE TABLE push_subscriptions (
    id          BIGSERIAL PRIMARY KEY,
    user_id     BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    endpoint    TEXT NOT NULL UNIQUE,
    p256dh      TEXT NOT NULL,
    auth        TEXT NOT NULL,
    device      TEXT NOT NULL DEFAULT '',
    failures    INT NOT NULL DEFAULT 0,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_ok_at  TIMESTAMPTZ
);
CREATE INDEX push_subscriptions_user ON push_subscriptions (user_id);

-- When a notice went to the user's devices; NULL until then. A notice that
-- changes (a day's strong matches grow) is sent again.
ALTER TABLE notifications ADD COLUMN pushed_at TIMESTAMPTZ;
-- Notices from before this are never sent.
UPDATE notifications SET pushed_at = created_at;
CREATE INDEX notifications_unpushed ON notifications (created_at) WHERE pushed_at IS NULL;

-- +goose Down
DROP INDEX IF EXISTS notifications_unpushed;
ALTER TABLE notifications DROP COLUMN IF EXISTS pushed_at;
DROP TABLE IF EXISTS push_subscriptions;
