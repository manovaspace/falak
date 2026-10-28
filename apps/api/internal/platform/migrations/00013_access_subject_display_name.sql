-- +goose Up
-- Self-reported display name for each Fryto account. Orbit access tokens carry
-- no name claim, so the name is set in Fryto and shown wherever the account
-- appears (profile, team, movement and receipt history).
ALTER TABLE fryto_access_subjects
  ADD COLUMN display_name VARCHAR(120),
  ADD CONSTRAINT fryto_access_subjects_display_name_check CHECK (display_name IS NULL OR char_length(btrim(display_name)) > 0);

-- +goose Down
ALTER TABLE fryto_access_subjects
  DROP CONSTRAINT fryto_access_subjects_display_name_check,
  DROP COLUMN display_name;
