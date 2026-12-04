-- name: LockPeopleState :exec
SELECT 1
FROM people.org_state
WHERE org_id = $1
FOR UPDATE;

-- name: ListPayslipsForPeriod :many
SELECT id, period, employee_id, party_id, engagement_id, status,
       allowance_minor_units::text AS allowance_minor_units,
       gross_minor_units::text AS gross_minor_units,
       kpi_bonus_minor_units::text AS kpi_bonus_minor_units,
       deduction_minor_units::text AS deduction_minor_units,
       net_minor_units::text AS net_minor_units,
       note, void_reason, version, created_at, updated_at
FROM people.payslips
WHERE org_id = $1 AND period = $2 AND status <> 'void'
ORDER BY employee_id;

-- name: GetPayslip :one
SELECT id, period, employee_id, party_id, engagement_id, status,
       allowance_minor_units::text AS allowance_minor_units,
       gross_minor_units::text AS gross_minor_units,
       kpi_bonus_minor_units::text AS kpi_bonus_minor_units,
       deduction_minor_units::text AS deduction_minor_units,
       net_minor_units::text AS net_minor_units,
       note, void_reason, version, created_at, updated_at
FROM people.payslips
WHERE org_id = $1 AND id = $2;

-- name: LockPayslip :one
SELECT id, period, employee_id, party_id, engagement_id, status,
       allowance_minor_units::text AS allowance_minor_units,
       gross_minor_units::text AS gross_minor_units,
       kpi_bonus_minor_units::text AS kpi_bonus_minor_units,
       deduction_minor_units::text AS deduction_minor_units,
       net_minor_units::text AS net_minor_units,
       note, void_reason, version, created_at, updated_at
FROM people.payslips
WHERE org_id = $1 AND id = $2
FOR UPDATE;

-- name: LockLivePayslipForEmployee :one
SELECT id, period, employee_id, party_id, engagement_id, status,
       allowance_minor_units::text AS allowance_minor_units,
       gross_minor_units::text AS gross_minor_units,
       kpi_bonus_minor_units::text AS kpi_bonus_minor_units,
       deduction_minor_units::text AS deduction_minor_units,
       net_minor_units::text AS net_minor_units,
       note, void_reason, version, created_at, updated_at
FROM people.payslips
WHERE org_id = $1 AND period = $2 AND employee_id = $3 AND status <> 'void'
FOR UPDATE;

-- name: InsertPayslip :exec
INSERT INTO people.payslips (
  id, org_id, period, employee_id, party_id, engagement_id, status,
  allowance_minor_units, gross_minor_units, kpi_bonus_minor_units,
  deduction_minor_units, net_minor_units, note
) VALUES (
  @id, @org_id, @period, @employee_id, @party_id, @engagement_id, 'draft',
  @allowance_minor_units::numeric, @gross_minor_units::numeric, @kpi_bonus_minor_units::numeric,
  @deduction_minor_units::numeric, @net_minor_units::numeric, @note
);

-- name: RefreshDraftPayslip :execrows
UPDATE people.payslips
SET party_id = @party_id,
    engagement_id = @engagement_id,
    allowance_minor_units = @allowance_minor_units::numeric,
    gross_minor_units = @gross_minor_units::numeric,
    kpi_bonus_minor_units = @kpi_bonus_minor_units::numeric,
    deduction_minor_units = @deduction_minor_units::numeric,
    net_minor_units = @net_minor_units::numeric,
    updated_at = now()
WHERE org_id = @org_id AND id = @id AND status = 'draft';

-- name: SetDraftPayslipNote :execrows
UPDATE people.payslips
SET note = $3, updated_at = now()
WHERE org_id = $1 AND id = $2 AND status = 'draft';

-- name: ApprovePayslip :execrows
UPDATE people.payslips
SET status = 'approved', updated_at = now()
WHERE org_id = $1 AND id = $2 AND status = 'draft';

-- name: VoidPayslip :execrows
UPDATE people.payslips
SET status = 'void', void_reason = $3, updated_at = now()
WHERE org_id = $1 AND id = $2 AND status IN ('draft', 'approved');

-- name: DeletePayslipLines :exec
DELETE FROM people.payslip_lines
WHERE org_id = $1 AND payslip_id = $2;

-- name: InsertPayslipLine :exec
INSERT INTO people.payslip_lines (id, org_id, payslip_id, position, kind, code, amount_minor_units)
VALUES (@id, @org_id, @payslip_id, @position, @kind, @code, @amount_minor_units::numeric);

-- name: ListPayslipLines :many
SELECT position, kind, code, amount_minor_units::text AS amount_minor_units
FROM people.payslip_lines
WHERE org_id = $1 AND payslip_id = $2
ORDER BY position;

-- name: SetPayslipFinanceEntry :execrows
UPDATE people.payslips
SET finance_entry_id = @finance_entry_id,
    finance_source_version = @finance_source_version,
    updated_at = now()
WHERE org_id = @org_id AND id = @id AND status = 'approved';

-- name: SetPayslipPaid :execrows
UPDATE people.payslips
SET status = 'paid',
    finance_payment_id = @finance_payment_id,
    money_account_id = @money_account_id,
    paid_at = @paid_at,
    updated_at = now()
WHERE org_id = @org_id AND id = @id AND status = 'approved';

-- name: ClearPayslipPayment :execrows
UPDATE people.payslips
SET status = 'approved',
    finance_payment_id = NULL,
    money_account_id = NULL,
    paid_at = NULL,
    updated_at = now()
WHERE org_id = @org_id AND id = @id AND status = 'paid';

-- name: SetPayslipDocumentDraftHash :execrows
UPDATE people.payslips
SET document_draft_hash = @document_draft_hash,
    updated_at = now()
WHERE org_id = @org_id AND id = @id AND status IN ('approved', 'paid');

-- name: GetPayslipFinanceState :one
SELECT finance_entry_id, finance_source_version, finance_payment_id, money_account_id, paid_at, document_draft_hash
FROM people.payslips
WHERE org_id = $1 AND id = $2;
