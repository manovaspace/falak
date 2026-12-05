# Falak product documentation

Status date: **2026-12-05**. Code base: `origin/main` at `20f2f067`. Issue states were read on 2026-12-05 with `gh`.

This folder describes what Falak does today, for whom, and why. It is product documentation, not a design proposal. Every rule cites the code that enforces it, so a reader can check it. Where the code and an older design document disagree, the code wins, and the difference is listed in [open-decisions.md](open-decisions.md) or [known-gaps.md](known-gaps.md).

## Reading order

| # | File | Read it to learn |
| --- | --- | --- |
| 1 | [README.md](README.md) | This index, the rules for trusting the set, and what "current" means. |
| 2 | [personas-and-roles.md](personas-and-roles.md) | Who uses Falak, which system role each person gets, and what each one must not see. |
| 3 | [permissions-visibility.md](permissions-visibility.md) | How a request is allowed or refused: entitlement, permission, site scope, amount limit, period lock, masking. Includes the full role-by-permission matrix. |
| 4 | [money-domain.md](money-domain.md) | The money model: natures, entries, bills, payments, accounts, day close, the hidden ledger, fiscal periods, report source. |
| 5 | [people-payroll.md](people-payroll.md) | Payslips, work-log pay, advances and settlements, and who sees pay. |
| 6 | [sales-tips.md](sales-tips.md) | Day close, the tip box, tip balances and tip payouts. |
| 7 | [assets.md](assets.md) | The asset register, status and moves, disposal, counts, reminders, QR scan and the money side. |
| 8 | [imports.md](imports.md) | Import batches, staged lines, review actions and what is not imported yet. |
| 9 | [open-decisions.md](open-decisions.md) | Decisions still waiting for the owner, each with a recommended default and the default the code applies now. |
| 10 | [known-gaps.md](known-gaps.md) | Features that are missing or partly built, with issue numbers. |

## How these docs relate to the other folders

| Folder | Kind of document | How to use it with this set |
| --- | --- | --- |
| `PRODUCT.md` (repo root) | Product brief: users, purpose, principles. | Background. This set adds the detail. |
| `docs/design/` | Design specs. Some are accepted targets, not built. Examples: `2026-11-26-money-domain-model.md`, `2026-11-27-iam-design.md`, `2026-11-27-assets-module.md`, `ledger-posting-table.md`. | Use for intent and for the planned shape. Check what is built against the code before relying on a sentence. |
| `docs/decisions/` (ADRs 052 to 089) | One decision per file, with context, alternatives and consequences. | Use for why a rule exists. Several ADRs name a test that enforces them. Some ADR consequences are not built yet (for example the ledger was "deferred" in ADR-088, but the code writes journal entries now). |
| `docs/flows/` | Screen flow specs for the web app. | Use for planned screen behaviour. Most finance and sales flows have no screen in the code yet. |
| `docs/ui/rules.md`, `docs/ui/decisions.md` | UI rules and the owner's dated answers. | Use for owner answers on screens. |
| `docs/archive/` | Old plans. | Not current. Do not cite. |

## Rules for trusting the set

1. **Code wins.** Routes, permission lists, validation and error codes in `apps/api/internal/` are the behaviour. A sentence in a design doc is not behaviour unless the code does it.
2. **An owner answer wins over an agent recommendation.** Where the owner answered (see `docs/ui/decisions.md`), the answer is the decision. If the code does something else, that is listed as a gap.
3. **A design doc is a target.** It is cited for intent. Its status line ("accepted") means the owner accepted the plan, not that it is built.
4. **Anything not found in code or docs is not written as a rule.** It is listed in [known-gaps.md](known-gaps.md) or [open-decisions.md](open-decisions.md).
5. Paths are relative to the repository root. Line numbers were checked at `20f2f067`. They may drift; the symbol name next to each line is the stable pointer.

## What "current" means here

- **Current** means: matches the code on `main` at `20f2f067`, and the issue states read on 2026-12-05.
- A feature counts as **built** when the route or function exists in code and is wired into the router or a write path. A feature with only a database column, a flag with no writer, or a test is marked **partly built**.
- A feature with an API but no web route is marked **API only**. The web app currently has pages for finance (expenses, payments, accounts, categories, current accounts, providers), inventory (including inventory reports), people (payroll, staff, KPI), org (members, roles, parties, audit, plan, brand), `/me` and the sign-in pages (`apps/web/src/app/`). It has no pages for sales day close, tips, cheques, assets, imports, discrepancies, finance reports or payslips.

## Conventions

- **Units.** Stored money is in minor units. For payroll, minor units are Rials and 1 Toman = 10 Rials (`apps/api/internal/modules/people/payslips.go`, `tomanToMinor`). The cashier default limit is 100,000,000 minor units, which is 10,000,000 Toman (`apps/api/internal/modules/identity/store.go:14`).
- **Calendar.** Fiscal periods are Jalali months, in the Tehran zone (+03:30, no daylight saving) (`apps/api/internal/modules/ledger/jalali.go`). Payroll periods are Jalali `YYYY-MM` too (PR #855, #416); see [people-payroll.md](people-payroll.md). Tip periods are not period-keyed.
- **Language.** This set is written in English. The web app's default locale is Persian (`apps/web/src/lib/i18n.tsx`, `useState<Locale>("fa")`). English is a full translation with the same keys (Falak `AGENTS.md`, Stack section).
- **Permission names** are the exact strings in code, for example `finance.entries.write`. Legacy aliases such as `expenses.read` are listed in `permissionAliases` (`apps/api/internal/modules/identity/permissions.go:286`).
- **Persian names** appear only where the code uses them, such as «مرکز اصلی» (the default site name, `apps/api/internal/modules/structure/store.go:15`).

## Module names in the code

The six entitlement keys are in `apps/api/internal/modules/entitlements/entitlements.go` (`knownModules`). A module route group is guarded by `entitlements.RequireModule` in `apps/api/internal/httpapi/routes.go` (calls at lines 393, 406, 582, 787, 846, 873 and 1170).

| Module (Go package) | Entitlement key | Mounted in `routes.go` | Web |
| --- | --- | --- | --- |
| `expenses` (money entries, payments, cheques, categories) | `finance` | `RegisterExpenses`, line 399 | Yes, `/finance/*` pages |
| `ledger/periods` (fiscal period close and reopen) | `finance` (shares the finance prefix, line 435) | line 437 | No |
| `reports` (profit and loss, cash, totals) | `finance` (line 1170) | `RegisterReports`, line 1163 | No |
| `sales` (channels, day close, tips) | `sales` (line 787) | `RegisterSales`, line 781 | No |
| `people` (payroll, staff, KPI) | `people` (line 582) | `RegisterPeople`, line 576 | Yes, `/people/*` pages |
| `assets` | `assets` (line 846) | `RegisterAssets`, line 841 | No |
| `imports` | `imports` (line 873) | `RegisterImports`, line 868 | No |
| `inventory` | `inventory` (line 393) | `RegisterInventory`, line 386 | Yes, `/inventory/*` pages |
| `discrepancies` (cross-module inbox) | none; not behind a module switch | `RegisterDiscrepancies`, line 610 | No |
| `structure` (sites) | none | `RegisterStructure`, line 592 | No |
| `parties` | none | `RegisterParties`, line 599 | Yes, `/org/parties` |
| `identity` (sign-in, members, roles, permissions) | none | `RegisterIdentity`, line 228 | Yes, `/org/members`, `/org/roles` |

Route prefixes are the `*RoutePrefixes` variables, for example `expensesRoutePrefixes` (line 1397). The `sales`, `assets` and `imports` modules have no web pages yet.
