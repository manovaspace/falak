-- +goose Up
-- Payment events leave Fryto through a transactional outbox, so a payment
-- cannot commit without its event and an event cannot publish without its
-- payment. Consumers are at-least-once; the envelope id is the idempotency key.
--
-- The table lives in the public schema, beside the audit and provisioning
-- bookkeeping, because it belongs to the service rather than to a tenant domain.
-- It carries no row-level security: only the relay and the producing
-- transaction touch it, and every row names the organization it belongs to.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

CREATE TABLE IF NOT EXISTS public.outbox_events (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    subject text NOT NULL,
    envelope jsonb NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    published_at timestamptz,
    attempts bigint NOT NULL DEFAULT 0,
    last_error text
);

-- squawk-ignore require-concurrent-index-creation -- the table is new and empty in this migration
CREATE INDEX IF NOT EXISTS outbox_events_pending_idx
    ON public.outbox_events (id) WHERE published_at IS NULL;

-- +goose Down
DROP TABLE IF EXISTS public.outbox_events;
