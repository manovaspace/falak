---
title: ADR-086 Cheques
description: Payment cheques settle obligations before cash clears, while guarantee cheques remain a separate register and every status change is an event.
rule: "Money moves only at clearing; obligations settle at delivery or receipt; guarantee cheques are a register."
status: accepted
date: 2026-11-28
supersedes: []
superseded_by: []
amends: []
related: [52, 79, 83, 85, 88, 89]
enforced_by: "apps/api/internal/modules/expenses/cheque_machine_test.go:TestChequeTransitionMatrix (M4 #456); apps/api/internal/modules/expenses/cheque_machine_test.go:TestChequeTransitionMoneyEffect (M4 #456); apps/api/internal/modules/expenses/guarantees_test.go:TestGuaranteeTransitionMatrix (M4 #456); apps/api/internal/modules/expenses/guarantees_integration_test.go:TestGuaranteeCreateNoMoneyEffectAndPaymentRefusal (M4 #456)."
scope: clients
tags: [architecture, finance, money, cheques, jalali]
---

# ADR-086: Cheques

## Status

Accepted, 2026-11-28. This ADR records all of [money domain model, section 18](../design/2026-11-26-money-domain-model.md#18-cheques-چک), including its entities, transitions, corner cases, permissions and scope.

## Context

Under the Iranian cheque model described by the design, a new cheque is registered in Sayad by the drawer, confirmed by the named payee, and transferred to another person through Sayad. Paper endorsement no longer transfers a Sayad cheque, and bearer cheques are not allowed. Clearing happens through the bank after deposit for collection; a bounced cheque receives a bank certificate of non-payment. Guarantee cheques instead secure obligations such as rent, employment or a contract.

Falak must represent these steps without treating an uncleared cheque as cash. The accepted design also keeps Sayad and bank integration outside v1.

## Decision

### Registry and Sayad boundary

Falak keeps cheque books, cheques and append-only cheque events. A cheque has direction `issued` or `received` and purpose `payment` or `guarantee`; issued cheques may come from a cheque book. The registry carries the parties, money account where applicable, amount, currency, issue and due dates, Sayad steps, status, replacement link and attachments.

Falak stores and validates the 16-digit Sayad ID and enforces uniqueness per organization. Staff perform Sayad actions in their bank application and record manual ticks in Falak. There is no Sayad integration in v1. Front and back photos, the Sayad confirmation screenshot and the non-payment certificate are core attachments. [Sections 18.1-18.2](../design/2026-11-26-money-domain-model.md#181-iranian-context-the-model-must-follow) define this boundary.

### Payments, obligations and balances

A payment cheque is a payment with `method = cheque` and `cheque_id`. It allocates to obligations like any other payment, including partial payment alongside cash, but its money moves only when it clears. [Section 18.3](../design/2026-11-26-money-domain-model.md#183-how-a-cheque-relates-to-payments-and-obligations) sets the accounting effects:

- **Issued:** delivery settles the supplier obligation and creates the cheques-payable liability. Clearing reduces the bank account and closes that liability. A bounce reopens the obligation and reduces the liability.
- **Received:** receipt settles the customer receivable and creates the cheques-in-hand asset. Clearing increases the deposit account and reduces that asset. A bounce reopens the receivable and reduces the asset.
- **Returned:** the payment is voided and the obligation or receivable reopens unless a replacement handles it.

Account balances and reconciliation never include uncleared cheques. The account view shows the balance and the separate balance after due cheques.

A guarantee cheque creates no payment, allocation or ledger posting. Its register holds the party, amount, reason (`rent_deposit`, `employment` or `contract`) and expected return date, and appears on the party page and guarantee-cheque list. It is security, not a payment, and never moves money unless enforced.

### Event-only lifecycle

Every transition appends an event; no status is edited directly. A mistaken transition is undone by a reverse event with a reason, never by rewriting history. [Section 18.4](../design/2026-11-26-money-domain-model.md#184-statuses-and-transitions) defines the allowed paths:

- **Issued:** `drafted → registered → delivered`; from `delivered`, either `cleared` or `bounced`; `cancelled` is allowed from `drafted` or `registered`; `returned` is allowed from `delivered` or `bounced`.
- **Received:** `received → confirmed → deposited`; from `deposited`, either `cleared` or `bounced`; `confirmed → transferred`; `returned` is allowed from `received`, `confirmed` or `bounced`.

A transferred received cheque has its Sayad transfer registered, becomes our payment to a supplier, settles that obligation and reduces cheques in hand. A bank error may be recorded as an owner-only reverse event from `cleared` to `bounced` with a reason.

### Bounce and replacement

A bounce records the bank reason and date and attaches the non-payment certificate. The linked payment is reversed so the supplier bill or customer receivable opens again; other records are not edited. Bank bounce fees are an `operating` entry in the bank-fee category linked to the cheque. Falak keeps a follow-up note and date, while legal steps stay outside Falak.

A replacement is a new cheque with `replaces_cheque_id`; the old cheque moves to `returned`. These rules come from [section 18.5](../design/2026-11-26-money-domain-model.md#185-bounce-handling).

### Jalali calendar, reminders and validation

The cheque calendar groups issued and received cheques by Jalali due date per money account and site, with a running balance after cheques for issued items. Finance-home reminders cover issued cheques due in three days with a short account balance, received cheques due today but not deposited, delivered cheques not registered in Sayad, and guarantee cheques past their return date. [Section 18.6](../design/2026-11-26-money-domain-model.md#186-calendar-and-reminders) is authoritative.

The accepted [corner cases](../design/2026-11-26-money-domain-model.md#187-corner-cases) also apply:

- A due date before the issue date is refused. A due date in a closed period is allowed, and clearing posts in the period when it clears.
- A lost or stolen issued leaf is cancelled with a reason and the bank stop notice. A received cheque stopped by its drawer is bounced with that reason.
- A third-party drawer's party may differ from the counterparty, and both remain visible.
- Deposit, rent and similar cheques use the payment nature and category required by the money model. A foreign-currency cheque is allowed, its cleared IRR amount is recorded at clearing, and v1 adds no conversion logic.
- A finished or cancelled book accepts no new leaves; existing cheques are unaffected. Duplicate Sayad IDs in one organization are refused.

The permissions are `finance.cheques.read`, `finance.cheques.write`, `finance.cheques.settle`, `finance.cheques.cancel`, `finance.cheque_books.manage` and `finance.guarantees.manage`, with the responsibilities listed in [section 18.8](../design/2026-11-26-money-domain-model.md#188-permissions). Cheque reading and the calendar are site-scoped through the money account's site.

V1 contains issued and received payment cheques, cheque books, the guarantee register, manual Sayad fields, photos, calendar, reminders, bounce handling and replacement. Sayad or bank synchronization, leaf printing, accountant cheque exports and promissory notes are later scope, as listed in [section 18.9](../design/2026-11-26-money-domain-model.md#189-scope).

## Rejected alternatives

- **Move money at delivery or receipt.** Rejected because the bank balance changes only at clearing.
- **Model a guarantee cheque as a payment.** Rejected because its register has no payment, allocation or ledger posting.
- **Edit cheque status or history directly.** Rejected because all transitions and corrections must remain events.
- **Require Sayad integration for v1.** Rejected in favour of validated identifiers, manual steps and attachments.

## Consequences

- Obligations can be settled before cash moves, so reports must distinguish obligations, cheque assets or liabilities, and cleared account balances.
- Every lifecycle correction preserves an auditable event trail, including bounces, returns and replacements.
- Staff remain responsible for Sayad and bank actions in v1; Falak records evidence and reminders rather than synchronizing them.
- Jalali due-date views and reminders are part of the cheque feature, not optional presentation work.
