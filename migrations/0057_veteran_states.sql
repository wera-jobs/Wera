-- +goose Up
-- Veteran status has three states now (wera-extension#229): not a
-- veteran, a veteran who is not a protected veteran, and a protected
-- veteran. "I am not a protected veteran" (and an old "no") meant the
-- person is not a veteran, and is stored as that.
UPDATE user_applicant
SET details = details || '{"veteran":"I am not a veteran"}'::jsonb
WHERE details->>'veteran' IN ('I am not a protected veteran', 'no');

-- +goose Down
UPDATE user_applicant
SET details = details || '{"veteran":"I am not a protected veteran"}'::jsonb
WHERE details->>'veteran' = 'I am not a veteran';
