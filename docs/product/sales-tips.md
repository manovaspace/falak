# Sales, day close and tips

Status date: 2026-12-05. Code at `origin/main` `20f2f067`.

This file covers the sales module: sales channels, the daily close of cash and the tip box, and tip balances and payouts. Web routes live at `/sales/day-closes` and `/sales/settings` (tips payout lives at `/finance/tips` pending `#1447`). Its entitlement key is `sales` (`apps/api/internal/modules/entitlements/entitlements.go`). Routes are in `apps/api/internal/modules/sales/handler.go:36-96`.

## Sales channels

A channel is a place where a sale happens. Each channel has a kind.

| Kind | Meaning |
| --- | --- |
| `dine_in` | Sales at the table. |
| `takeaway` | Sales to take away. |
| `own_delivery` | The business's own delivery. |
| `marketplace` | Sales through a marketplace. |
| `online` | Sales through the business's own online channel. |

Source: `apps/api/internal/modules/sales/store.go:17-21`.

Rules (`validateChannelState`, `store.go:104-140`):

- A name is required and is at most 120 characters.
- A marketplace channel must name a party (the marketplace). Refused with `SalesChannelPartyRequired` otherwise.
- The commission is in basis points, from 0 to 10,000 (`commission_basis_points`).
- The settlement delay is in days, zero or more (`settlement_delay_days`).

Commission and delay for Delino (a marketplace) are not set. The owner answered on 2026-12-01 that until figures are given, no commission is deducted. On 2026-12-02 the owner said the values are entered in the sales channel settings once known (`docs/ui/decisions.md`, items 6 of 2026-12-01 and 2 of 2026-12-02).

Permissions: `sales.channels.read` and `sales.channels.manage`, both org scope. Owner, admin and developer hold them (see the matrix in [permissions-visibility.md](permissions-visibility.md)).

## Business day

A business day is not the calendar day. A sale made after midnight but before the cut-off still belongs to the previous business day.

- Default cut-off: 04:00 (`apps/api/internal/platform/businessday/businessday.go:16-18`, `DefaultCutoff` of 4 hours).
- The owner answered on 2026-11-28 that the cut-off is set per organization, with an optional value per site. Per-site cut-off is implemented (`structure.sites.business_day_cutoff`, migration `00070`). See [known-gaps.md](known-gaps.md).

## Day close

A day close is the count for one site on one business day. It records the sales by payment method, the cash counted in the cash box and the cash counted in the tip box.

### Statuses

| Status | Meaning | Source |
| --- | --- | --- |
| `open` | Can be edited. | `apps/api/internal/modules/sales/day_close.go:21` |
| `closed` | Finalized. Can be reopened by a person with `sales.day_close.reopen`. | `day_close.go:23`; `day_close_postgres.go:708` |

### Actions

| Action | Code | Permission |
| --- | --- | --- |
| Create | `CreateDayClose`, `day_close_postgres.go:276` | `sales.day_close.write` |
| Edit | `UpdateDayClose`, `day_close_postgres.go:343` | `sales.day_close.write` |
| Close (finalize) | `CloseDayClose`, `day_close_postgres.go:403` | `sales.day_close.finalize` |
| Reopen | `ReopenDayClose`, `day_close_postgres.go:708` | `sales.day_close.reopen` |

Route permissions are in `apps/api/internal/modules/sales/handler.go:88-96`.

### Expected cash and over or short

Expected cash in a box is the opening amount, plus the cash sales (or cash tips for the tip box), plus cash in, minus cash out (`ExpectedCash`, `apps/api/internal/modules/sales/day_close.go:619-621`).

Over or short is the counted cash minus the expected cash. A positive number is over. A negative number is short (`OverOrShort`, `day_close.go:623-626`).

### Rules at close

- If the cash box or the tip box is over or short by any amount other than zero, a note is required (`difference_note`). Without it the close is refused with `SalesDayCloseDifferenceNoteRequired` (`day_close_postgres.go:566-570`; code `apps/api/internal/platform/apierr/codes_sales.go:16`).
- A tip box with no active tip box for the site is refused (`SalesTipBoxNotFound`, `day_close_postgres.go:552-554`).
- The owner answered on 2026-12-02 (item 7) that a non-zero tip-box difference opens a discrepancy. The code has a hook that opens cash over-short discrepancies for day closes (`SalesDiscrepancies`, `apps/api/internal/httpapi/routes.go:88`). Whether that hook covers the tip box was not checked. See [known-gaps.md](known-gaps.md).
- The owner answered on 2026-12-02 (item 3) that finalizing with a difference shows a confirmation and needs a note. The code enforces the note (see above). The confirmation is a web matter (not built; see [known-gaps.md](known-gaps.md)).

### Reopen

- A closed day close is reopened with a reason of at most 500 characters (`day_close_postgres.go:716-717`).
- Each change is kept as a revision (`day_close_postgres.go:814`, revision action `reopened`).

## Tips

Tips are money that customers leave for staff. Falak keeps tips apart from the business's own money. Each site has a tip box, a cash box that holds tips (ledger account 1102, see [money-domain.md](money-domain.md)).

### Tip pools

| Pool | Meaning | Source |
| --- | --- | --- |
| `shared` | Tips for a group of staff. Split among recipients. | `apps/api/internal/modules/sales/tip_payout.go:23-28` |
| `person` | Tips for one person. | Same |

Split modes (`tip_payout.go:32-34`):

| Mode | Used for | Rule |
| --- | --- | --- |
| `direct` | Person pool | The whole amount goes to the one person. The handler accepts no other mode for a person pool (`tip_payout_handler.go:121, 132`). |
| `equal` | Shared pool | The pool is split equally between the recipients. |
| `hours` | Shared pool | The pool is split by hours worked in a period (`YYYY-MM`). |

`SplitSharedTip` (`tip_payout.go:51-53`) rounds each share and gives any rounding remainder to the largest fractional part. A tie goes to the lower party id. The shares always add up to the total. An hours split with no minutes at all is refused.

### Payout kinds

| Kind | Meaning |
| --- | --- |
| `cash` | Paid out in cash from the tip box. |
| `food` | Paid in kind, as food, at its menu value. |

Owner answers. Food tips are recorded as food at menu value, charged against the tip balance that paid them (2026-12-02, item 1). The tip payout is recorded as a sale paid from the tip balance (2026-12-01, item 5).

### Tip balances

Rule. Tip balances are computed from the day closes and the tip payouts already made (`ComputeTipBalances`, `apps/api/internal/modules/sales/tip_payout.go:152`; `tipBalancesWith`, `tip_payout_store.go:97-130`).

Permission to read balances: `sales.day_close.read` (`handler.go:59-62`).

### Tip payouts

Permission to pay tips: `sales.tips.payout` (`handler.go:63-66`). It is held by owner, admin and developer only (matrix).

Rules (`apps/api/internal/modules/sales/tip_payout_handler.go`, function `createTipPayout`, lines 70-185):

- Every payout carries an idempotency key of at most 64 characters. Sending the same key again returns the earlier result (status 200 instead of 201) rather than paying twice.
- The same key used with a different payout is refused with 409, "idempotency key was used for a different tip payout" (`tip_payout_store.go`, `PayTips`, lines 131-241).
- The request must name a kind: `cash` or `food`. Any other value is refused (`tip_payout_handler.go:111-114`).
- A `food` payout needs a menu value above zero (`tip_payout_handler.go:118`).
- A `person` pool pays either the person's whole balance or a food menu value.
- A `shared` pool needs a split mode of `equal` or `hours` (`tip_payout_handler.go:137`) and the recipient party ids. An `hours` split needs the period in `YYYY-MM`.
- The site permission is checked before the payout (`tip_payout_handler.go`, line 89).
- A per-site lock (`LockTipPool`) serializes payouts from the same pool (`tip_payout_store.go:131-241`).
- The payout is posted to the money records in the same database transaction (`PostTipPayout`, `apps/api/internal/modules/expenses/tip_payout_finance.go:63`):
  - A cash payout writes an out entry in the nature `held_for_others`, from the tip box.
  - A food payout writes an entry in the nature `sales` (the food is sold from the tip balance).
  - A site with no active tip box is refused (`ErrTipBoxNotFound`, `tip_payout_finance.go:31-32`, `:103`).

## Worked example

Illustration only. The numbers are invented.

A site has a shared tip pool of 900,000 Rial and three recipients with 4, 2 and 2 hours worked. A payout in `hours` mode splits the pool by hours: 450,000, 225,000 and 225,000 Rial. Each share is a whole Rial. The same payout sent twice with one idempotency key pays once; the second request returns the first result.

## Open questions

- The cut-off per site (owner answer of 2026-11-28; not built). See [known-gaps.md](known-gaps.md).
- The confirmation step when finalizing a day close with a difference (owner answer of 2026-12-02). See [known-gaps.md](known-gaps.md).
- Delino commission and settlement delay figures (not set). See [open-decisions.md](open-decisions.md).
