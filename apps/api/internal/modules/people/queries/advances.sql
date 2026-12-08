-- Staff advances: the settlement a payslip carries (money design sections 3 and 7).

-- name: IsStaffPartyLinked :one
SELECT EXISTS (
  SELECT 1
  FROM people.employee_parties
  WHERE org_id = sqlc.arg(org_id)
    AND party_id = sqlc.arg(party_id)
);

-- name: GetAdvanceSettlement :one
SELECT party_id, amount_minor_units, repayment_entry_id, repayment_payment_id, offset_payment_id
FROM people.payslip_advance_settlements
WHERE org_id = sqlc.arg(org_id)
  AND payslip_id = sqlc.arg(payslip_id)
FOR UPDATE;

-- name: GetPayslipAdvanceSettlementAmount :one
-- Reads the settlement without a row lock, so a read-only transaction can carry it.
SELECT COALESCE((
  SELECT amount_minor_units
  FROM people.payslip_advance_settlements
  WHERE org_id = sqlc.arg(org_id)
    AND payslip_id = sqlc.arg(payslip_id)
), 0)::text AS amount_minor_units;

-- name: UpsertAdvanceSettlement :exec
INSERT INTO people.payslip_advance_settlements (
  org_id, payslip_id, party_id, amount_minor_units, recorded_by_subject
) VALUES (
  sqlc.arg(org_id), sqlc.arg(payslip_id), sqlc.arg(party_id), sqlc.arg(amount_minor_units), sqlc.arg(recorded_by_subject)
)
ON CONFLICT (org_id, payslip_id) DO UPDATE
SET amount_minor_units = EXCLUDED.amount_minor_units,
    recorded_by_subject = EXCLUDED.recorded_by_subject;

-- name: DeleteAdvanceSettlement :execrows
DELETE FROM people.payslip_advance_settlements
WHERE org_id = sqlc.arg(org_id)
  AND payslip_id = sqlc.arg(payslip_id);

-- name: SetAdvanceSettlementPosted :execrows
UPDATE people.payslip_advance_settlements
SET repayment_entry_id = sqlc.arg(repayment_entry_id),
    repayment_payment_id = sqlc.arg(repayment_payment_id),
    offset_payment_id = sqlc.arg(offset_payment_id)
WHERE org_id = sqlc.arg(org_id)
  AND payslip_id = sqlc.arg(payslip_id)
  AND repayment_entry_id IS NULL;

-- name: ClearAdvanceSettlementPosted :execrows
UPDATE people.payslip_advance_settlements
SET repayment_entry_id = NULL,
    repayment_payment_id = NULL,
    offset_payment_id = NULL
WHERE org_id = sqlc.arg(org_id)
  AND payslip_id = sqlc.arg(payslip_id);
