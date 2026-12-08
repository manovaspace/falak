---
title: M3 owner review — flow specs and layout drafts
description: Approval checklist and open owner questions for the six M3 screens (#541).
---

# M3 owner review

Six M3 flow specs and layouts for reports, access review, offboarding, and refusal/request-access (#541, milestone #455).

**Status:** approved on 2026-12-08. The owner answered questions 1 to 12 one by one, each with its recommended default, and approved all six layouts. See [decisions.md](decisions.md#2026-12-08--m3-answers-and-layouts-approved).

## What the owner must approve (one line per screen)

1. **Profit and loss report & unit switch** ([`finance/reports-profit-and-loss`](../flows/finance/reports-profit-and-loss.md), layout [`m3-layouts/reports-profit-and-loss`](m3-layouts/reports-profit-and-loss.md)): Approve `/finance/reports` (P&L tab) with the `TOMAN` / `USD` / `GOLD_18K_GRAM` unit switch, KPI strip (`sales.net`, `gross_profit`, `operating_profit`, `net_profit`), fixed 10-nature sections, outside-profit card, valuation warnings, payroll masking, and CSV export across 390/768/1440 px.
2. **Cash per account report** ([`finance/reports-cash`](../flows/finance/reports-cash.md), layout [`m3-layouts/reports-cash`](m3-layouts/reports-cash.md)): Approve the Cash tab on `/finance/reports` showing `total_balance_minor` and per-account balances as of date `at` and `site`, without the USD/gold unit switch in v1, and CSV export across 390/768/1440 px.
3. **Totals report** ([`finance/reports-totals`](../flows/finance/reports-totals.md), layout [`m3-layouts/reports-totals`](m3-layouts/reports-totals.md)): Approve the Totals tab on `/finance/reports` with `group_by` (`site`, `category`, `recorder`, `nature`), the `TOMAN` / `USD` / `GOLD_18K_GRAM` unit switch, summary `Stat` strip, grouped `AdaptiveEntityTable`, and CSV export across 390/768/1440 px.
4. **Access review** ([`org/access-review`](../flows/org/access-review.md), layout [`m3-layouts/access-review`](m3-layouts/access-review.md)): Approve `/org/access-review` with "By permission" and "By member" modes, searchable `Combobox` pickers, site-scoped results, CSV export, and deep links from `/org/roles` and `/org/members` across 390/768/1440 px.
5. **Offboarding checklist & handover** ([`org/offboarding`](../flows/org/offboarding.md), layout [`m3-layouts/offboarding`](m3-layouts/offboarding.md)): Approve the `full` `ResponsiveSheet` triggered before suspend/remove on `/org/members` listing petty cash, open drafts, and assigned discrepancies with selective handover to an active member across 390/768/1440 px.
6. **Refusal sentence & request access** ([`workspace/refusal-and-request-access`](../flows/workspace/refusal-and-request-access.md), layout [`m3-layouts/refusal-and-request-access`](m3-layouts/refusal-and-request-access.md)): Approve the structured `403` refusal sentence (`reason`, `fixable_by`), the one-tap «درخواست دسترسی» dialog (`POST /api/v1/me/access-requests`), and the incoming requests queue (`/org/access-requests`) across 390/768/1440 px.

## Open questions, each with the recommended default

| # | Screen | Question | Recommended default |
| --- | --- | --- | --- |
| 1 | P&L | Default period on first open: current Jalali month, or last 30 days? | Current Jalali month (`Asia/Tehran`) |
| 2 | Reports | One `/finance/reports` route with 3 `Tabs` (`سود و زیان` \| `نقدینگی` \| `جمع‌بندی`), or 3 separate routes? | One `/finance/reports` route with `Tabs` |
| 3 | P&L / Unit switch | Offer `IRR` (ریال) in the unit switch alongside `TOMAN`, `USD`, `GOLD_18K_GRAM`? | No; keep Toman as the local unit |
| 4 | Cash | Should Cash per account also support `USD` / `GOLD_18K_GRAM` conversion (needs #1124), or stay in Toman/native currency? | Toman/native currency in v1 |
| 5 | Cash | Show inactive accounts (`is_active = false`) by default or hide zero-balance inactive accounts? | Show all non-zero; hide zero-balance inactive |
| 6 | Totals | Default `group_by` on first open: `site` or `category`? | `site` (matches API default) |
| 7 | Access review | Own nav section `/org/access-review` under Org, or a tab inside `/org/roles`? | Own nav section `/org/access-review` |
| 8 | Access review | Default mode on open: "By permission" or "By member"? | By permission |
| 9 | Offboarding | When `total_open == 0`, skip the offboarding sheet straight to `ConfirmDialog`, or show the empty sheet? | Skip straight to `ConfirmDialog` when `total_open == 0` |
| 10 | Offboarding | Should "Select all" be checked by default when `total_open > 0`? | Unchecked by default |
| 11 | Request access | Should the incoming queue live at `/org/access-requests` or as a tab/section on `/org/members`? | Section/tab on `/org/members` (or `/org/access-requests` linked from bell) |
| 12 | Request access | Offer «درخواست دسترسی» for `amount_limit_exceeded` as well, or only `forbidden` and `scope`? | `forbidden` and `scope` only in v1 |

## API gaps to decide before implementation

- **No approve/dismiss endpoint for access requests (#1123):** `GET /api/v1/iam/access-requests` returns requests with `status: "pending"`, and there is no `PATCH` / `POST .../resolve|dismiss` endpoint yet.
- **`GET /api/v1/reference-units` permission and `cash` unit param (#1124):** `GET /api/v1/reference-units` requires `finance.entries.read` rather than `reports.read`, and `GET /api/v1/reports/cash` does not accept `unit` (`USD` / `GOLD_18K_GRAM`).

## Notes for the reviewer

- Nothing has been built. Gallery and Storybook screens are `none yet`.
- Existing M2 (`#532`), M4 (`#608`), and `#538` docs and issues are untouched.
