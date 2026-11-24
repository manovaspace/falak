-- +goose Up
-- Member contacts. The member list shows a name, then the phone, then the
-- email, and never an id. The identity store keeps the contact a member arrived
-- with: the phone or email of the invitation the member accepted. Both columns
-- are nullable and carry no default. The table already has FORCE row-level
-- security from 00029, which covers the new columns, and the runtime role's
-- table grants cover them too, so no grant is added.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

ALTER TABLE identity.access_subjects
  ADD COLUMN phone text,
  ADD COLUMN email text;

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore ban-drop-column -- rolling back discards only the contact columns this migration added
ALTER TABLE identity.access_subjects
  DROP COLUMN email,
  DROP COLUMN phone;
