---
title: ADR-053 Tenant field configuration
description: Optional per-tenant fields are validated configuration stored in a versioned extras column, not per-tenant DDL and not column hiding.
rule: "Store optional per-tenant fields in a validated, versioned extras column and never create per-tenant DDL. Keep required fields as relational columns, and omit or mask sensitive fields in API serializers unless the caller holds the scoped permission."
status: accepted
date: 2026-11-04
supersedes: []
superseded_by: []
amends: []
related: [42, 45, 52]
enforced_by: apps/api/internal/modules/inventory/extras_test.go:TestExtrasValidationRejectsUnknownFields
scope: clients
tags: [architecture, tenancy, fields, fryto]
---

# ADR-053: Tenant field configuration

Moved from the Manova handbook on 2026-11-22; the handbook keeps a stub.

## Status

> **Note (2026-11-21):** The module named `receipts` here does not exist; the module is `expenses`. The enforcing tests are `clients/manova/falak/apps/api/internal/modules/inventory/extras_test.go` and `clients/manova/falak/apps/api/internal/modules/expenses/extras_test.go`, both `TestExtrasValidationRejectsUnknownFields`; `receipts/extras_test.go` does not exist.

Accepted, 2026-11-04. Answers question 2 in
`handbook/docs/superpowers/plans/2026-11-04-architecture-decisions.md`.

## Context

Some tenants need line items on a receipt, some do not; some want extra fields per item. Today the
shape is fixed by migrations, so a new tenant need becomes a schema change for every tenant.

## Decision

**Optional fields are configuration, not schema.**

- Required fields stay relational columns.
- Optional fields live in a validated `extras` JSON column carrying a schema version.
- Each module owns an allowlist of optional fields and a JSON-schema-like definition stored per
  organization. The API validates writes against it; the product renders from it.
- No per-tenant DDL. The same migration serves every tenant.

### Receipt line items (`receipt_lines`)

Receipt lines are a real relational table (`receipt_lines`), always present in the relational
schema. They are not stored in the optional `extras` JSON, because line items alter totals, tax
calculations, reports and inventory movements.

An organization-level capability flag (`receipt_lines_enabled`) toggles the UI presentation and API
line-item validation. The relational table stays intact across all tenants.

### Field visibility and sensitive fields

There is no generic field-level ACL or column-hiding engine.

- Access to sensitive fields (for example admin versus staff seeing cost price, margins or supplier
  pricing) is gated by explicit scoped permissions such as `inventory.cost.read`.
- Sensitive fields are masked or omitted server-side in API serializers when the caller lacks the
  permission.

## Rejected alternative

Field-level entitlements that hide columns. Hiding is a read policy, not a shape policy: it leaves
writes, exports and audit views inconsistent, and every query becomes tenant-dependent.

## Consequences

- A malformed or outdated `extras` document is a validation error, never a silent drop.
- Reports must read required columns plus the validated extras, not assume a fixed wide row.
- Changing a field definition is a data migration with a version bump, reviewed like schema.
- `receipt_lines` exists for every tenant; `receipt_lines_enabled` changes what the product renders
  and validates, not the schema.
- Sensitive fields are omitted or masked in API serializers unless the caller holds the scoped
  permission; there is no column-hiding layer.
