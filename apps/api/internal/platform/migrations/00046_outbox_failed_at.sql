-- +goose Up
-- The relay parks an event it can never publish (an envelope that fails
-- UnmarshalEnvelope, or a row that reached the attempt limit) by stamping
-- failed_at, so the rows behind it keep flowing. Parked rows stay in the table
-- for an operator to inspect; nothing deletes them.
--
-- Expand only: a nullable column with no default, so the table is not rewritten.
-- The runtime role's table-level grant from 00037 already covers the new column.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

ALTER TABLE public.outbox_events ADD COLUMN IF NOT EXISTS failed_at timestamptz;

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

ALTER TABLE public.outbox_events DROP COLUMN IF EXISTS failed_at;
