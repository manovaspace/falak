-- +goose Up
-- Payment ledger for receipts. A receipt records what was owed or purchased; a
-- payment records each movement of money against it, so partial payments and
-- corrections (voids) stay auditable instead of overwriting amounts.
ALTER TABLE receipts
  ADD COLUMN due_on DATE;

CREATE TABLE receipt_payments (
  id UUID PRIMARY KEY,
  receipt_id UUID NOT NULL REFERENCES receipts(id) ON DELETE RESTRICT,
  entered_amount NUMERIC(24,8) NOT NULL CHECK (entered_amount > 0),
  amount_minor_units NUMERIC(30,0) NOT NULL CHECK (amount_minor_units > 0),
  paid_at TIMESTAMPTZ NOT NULL,
  recorded_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  method VARCHAR(20) NOT NULL CHECK (method IN ('cash','card','transfer','cheque','other')),
  reference VARCHAR(120),
  note TEXT,
  recorded_by_subject VARCHAR(128) NOT NULL,
  -- Optional: a payment recorded inline with its receipt has no caller key.
  idempotency_key VARCHAR(64) UNIQUE,
  voided_at TIMESTAMPTZ,
  voided_by_subject VARCHAR(128),
  void_reason VARCHAR(200),
  -- Toman amounts are stored as entered and as Rial minor units (1 toman = 10
  -- rial), so both columns must agree exactly.
  CHECK (amount_minor_units = entered_amount * 10),
  -- A void is recorded once, with who and why; a reason shorter than 3
  -- characters is not an explanation.
  CHECK (
    (voided_at IS NULL) = (voided_by_subject IS NULL)
    AND (voided_at IS NULL) = (void_reason IS NULL)
    AND (voided_at IS NULL OR char_length(btrim(void_reason)) >= 3)
  )
);

CREATE INDEX receipt_payments_active_idx
  ON receipt_payments(receipt_id, paid_at)
  WHERE voided_at IS NULL;

-- The full ledger (paid and voided rows) and the receipt_id foreign-key check
-- cannot use the partial index above.
CREATE INDEX receipt_payments_receipt_idx
  ON receipt_payments(receipt_id, paid_at);

-- Recorded payments are append-only: only the first void may change a row.
-- +goose StatementBegin
CREATE FUNCTION receipt_payments_append_only() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF TG_OP = 'DELETE' THEN
    RAISE EXCEPTION 'receipt_payments is append-only: payment % cannot be deleted', OLD.id;
  END IF;
  IF OLD.voided_at IS NOT NULL THEN
    RAISE EXCEPTION 'receipt_payments is append-only: voided payment % cannot be changed', OLD.id;
  END IF;
  IF NEW.id IS DISTINCT FROM OLD.id
    OR NEW.receipt_id IS DISTINCT FROM OLD.receipt_id
    OR NEW.entered_amount IS DISTINCT FROM OLD.entered_amount
    OR NEW.amount_minor_units IS DISTINCT FROM OLD.amount_minor_units
    OR NEW.paid_at IS DISTINCT FROM OLD.paid_at
    OR NEW.recorded_at IS DISTINCT FROM OLD.recorded_at
    OR NEW.method IS DISTINCT FROM OLD.method
    OR NEW.reference IS DISTINCT FROM OLD.reference
    OR NEW.note IS DISTINCT FROM OLD.note
    OR NEW.recorded_by_subject IS DISTINCT FROM OLD.recorded_by_subject
    OR NEW.idempotency_key IS DISTINCT FROM OLD.idempotency_key
  THEN
    RAISE EXCEPTION 'receipt_payments is append-only: recorded fields of payment % cannot change', OLD.id;
  END IF;
  RETURN NEW;
END
$$;
-- +goose StatementEnd

CREATE TRIGGER receipt_payments_append_only
  BEFORE UPDATE OR DELETE ON receipt_payments
  FOR EACH ROW EXECUTE FUNCTION receipt_payments_append_only();

-- +goose Down
DROP TRIGGER receipt_payments_append_only ON receipt_payments;
DROP FUNCTION receipt_payments_append_only();
DROP INDEX receipt_payments_receipt_idx;
DROP INDEX receipt_payments_active_idx;
DROP TABLE receipt_payments;
ALTER TABLE receipts
  DROP COLUMN due_on;
