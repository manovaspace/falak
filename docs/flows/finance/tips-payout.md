---
id: finance/tips-payout
module: finance
personas: [owner, admin, site_manager, accountant]
devices: [phone, tablet, desktop]
routes: [/finance/tips]
permissions: [sales.tips.payout, sales.day_close.read, structure.sites.read]
entitlement: sales
status: "approved 2026-12-08"
---

# Tips payout (پرداخت انعام)

> M6 flow spec and layout draft (#548, milestone #458). Nothing here is owner-approved. This spec is new: no tips spec existed before. It describes the minimal page built on 2026-12-05 (decision log, "Minimal finance pages") and extends it to the shared pool. Copy keys use the `tips.*` prefix (the existing `finance.ts` keys are kept). Layout: [m6-layouts/tips-payout](../../ui/m6-layouts/tips-payout.md). Design and API source: [money model section 8](../../design/2026-11-26-money-domain-model.md#8-tips-separate-from-salary), [sales API doc](../../../apps/api/docs/modules/sales.md), `apps/api/internal/modules/sales/tip_payout_handler.go`, `tip_payout_store.go`, `tip_payout.go`. The menu-value rule for food is decision 2026-12-01, item 5 (paid "in kind", recorded as a sale paid from the tip balance).

## Job
Each site holds tips that customers left. I see what each person and the shared pool hold, and I pay it out: the whole balance of one person in cash, or the shared pool split among the people who worked.

## Entry points
- Finance manifest section «انعام» → `/finance/tips` (shown to `sales.tips.payout`, with `sales.day_close.read`).
- Day close results that hold a tip box difference (discrepancy link, decision 2026-12-02 item 7).

## Steps
1. Choose the site. The site list is the caller's sites (`structure.sites.read`). The default is the first site.
2. Read the balances: `GET /api/v1/sales/tips/balances?site_id=` returns the shared pool (`shared_minor`) and each person's balance (`party_id`, `party_name`, `amount_minor`). Balances are derived from closed day closes minus payouts already made.
3. **Cash to one person.** Pick a person with a positive balance. The payout pays the whole balance in cash from the tip box. The sheet shows the amount and asks for confirmation (`ConfirmDialog`, cancel first). The request is `POST /api/v1/sales/tips/payouts` with `{site_id, pool: "person", person_party_id, kind: "cash", idempotency_key}`. There is no amount field: the server computes the amount.
4. **Food to one person (in kind).** The person's balance pays part of a meal at menu value. The sheet asks for the menu value in Toman, which must be positive and not above the balance. The request is `{pool: "person", kind: "food", menu_value_minor, ...}`. Food is in the API; it is out of v1 by default (see Open questions).
5. **Shared pool.** Pick the recipients (staff at the site), and the split: `equal` (every recipient the same) or `hours` (by minutes worked in the chosen Jalali month, from work logs at the site). Hours need `period` (`YYYY-MM`). The request is `{pool: "shared", recipient_party_ids, split_mode, period?, idempotency_key}`.
6. Read the result. `201` (new payout) or `200` (same `idempotency_key` replayed) both mean the payout exists. The result sheet lists each recipient's `amount_minor` from the response `lines`. The hours split is known only at commit, so the amounts show after the request, not before.
7. The balances reload. A payout with the same idempotency key is never paid twice. A new site or person clears the key.

## States
- **Loading:** balances show `Skeleton` rows delayed by `SKELETON_DELAY_MS` (`useDelayedLoading`, 150 ms delay so fast responses avoid skeleton flash).
- **Empty (no balance at the site):** «انعامی برای این مرکز ثبت نشده است.» The pay controls are hidden.
- **Empty (shared pool zero):** the shared section shows «صندوق مشترک خالی است.»
- **Error (balances):** inline `Alert` «موجودی انعام بارگذاری نشد.» with `common.retry`.
- **Masked:** tip balances are not payroll data; IAM section 7 does not mask them. The masked case is the control set: without `sales.tips.payout` the balances show and the pay controls are hidden (read-only). Not a data mask.
- **Refused:** without `sales.day_close.read` the balances are refused and the page shows «به این بخش دسترسی ندارید». A site outside the caller's scope is not listed.

## Rules
- The API gates the balances route with `sales.day_close.read` at the site, and the payout route with `sales.tips.payout` at the site (`requireSiteAnyPermission`). The entitlement is `sales` (the route group guard), not `finance`.
- Cash to a person pays the whole balance. A partial cash payout is not supported by the API (see Open questions).
- Shared split: each recipient gets a share in proportion to their weight (equal weight, or minutes worked). The remainder goes one unit each to the largest fractions, so the shares always add up to the pool. Recipients listed twice are refused.
- Whole Toman: the API has no whole-Toman check for tips (G15). The form enters Toman and sends Toman × 10. A split share below a whole Toman is possible under the current API; the owner decides (Open questions).
- The tip box is its own cash box. A cash payout posts out-entries of nature `held_for_others` from it; food posts a sale at menu value. Tips never enter salary (money model section 8).
- The idempotency key is one UUID per attempt, kept until the payout succeeds, so a retry after a timeout cannot pay twice.
- Names only: the list shows party names. An empty name shows «نام ثبت نشده» (not the id).

## Refusals

| Operation | Status | Code | Copy |
| --- | --- | --- | --- |
| Cash or food to person | 400 | `invalid_request` («no tip balance to pay for this person») | «این نفر مانده انعام ندارد.» (`tips.refusedNoBalance`, proposed) |
| Food | 400 | `invalid_amount` («menu value exceeds the balance») | «مبلغ غذا بیشتر از مانده انعام این نفر است.» (`tips.refusedFoodTooHigh`, proposed) |
| Food | 400 | `invalid_amount` («menu value must be positive») | «مبلغ منوی غذا باید بیشتر از صفر باشد.» (proposed) |
| Shared | 400 | `invalid_request` («no shared tip balance») | «مانده صندوق مشترک این مرکز صفر است.» (`tips.refusedNoShared`, proposed) |
| Shared, hours | 400 | `invalid_request` («no hours recorded») | «برای این دوره ساعت کاری ثبت نشده است. تقسیم برابر را انتخاب کنید.» (`tips.refusedNoHours`, proposed) |
| Shared | 400 | `invalid_request` (split mode, kind) | «این گزینه برای این نوع پرداخت مجاز نیست.» (proposed) |
| Any | 400 | `invalid_id` («party not found») | «این طرف حساب پیدا نشد.» (proposed) |
| Any | 400 | `sales_tip_box_not_found` | «صندوق انعام این مرکز تعریف نشده است.» (`tips.refusedNoTipBox`, proposed; the code is raised by day close, the payout path to be confirmed) |
| Any | 409 | `conflict` (idempotency key reused for a different payout) | «این پرداخت قبلاً با داده‌های دیگری ثبت شده است. فهرست را دوباره بارگذاری کنید.» (proposed) |
| Any | 403 | `forbidden` | «برای پرداخت انعام در این مرکز دسترسی ندارید.» (proposed) |
| Any | 503 | `service_unavailable` | «سرویس پرداخت انعام در دسترس نیست.» (proposed) |
| Any | 5xx | (none) | «کارش جور نشد. یه دفه دیگه امتحان کنین.» (`actionFailedFallback`, exists) |

## API gaps
- **G14. No dry run.** The hours split and the shares are known only after the payout. The owner can not see the amounts before confirming. Proposed: a preview route, or return the planned lines from the balances route for a chosen split.
- **G15. No whole-Toman rule on tips.** The #1105 rule covers People amounts and engagement rates. Tip payouts accept any integer `menu_value_minor` and any split share in Rial minor units, so a share can fall off a multiple of 10. Proposed: apply #1105 to tips (refuse `fractional_toman`, and split in whole Toman units).
- **G16. No payout history.** There is no `GET` for past payouts, so the «پرداخت‌شده» column (open in decision 2026-12-05) cannot be shown.
- **G17. Existing page uses a plain table.** The balances are a list; the rule is one list pattern (decision 2026-11-24, Q1). This draft uses the kit list shape.

## Acceptance
- Given an owner at 390 with a person who holds 1,200,000 Toman, when they confirm the cash payout, then `POST` sends `pool: "person"`, `kind: "cash"` and no amount, and the balance reloads at zero.
- Given the same idempotency key sent twice after a timeout, when the second request answers `200`, then the page shows the payout as done and the balance is paid once.
- Given a shared pool of 3,000,000 Toman, three recipients, and split `equal` at 768, when the payout succeeds, then the result sheet lists three amounts that add up to 3,000,000 Toman.
- Given split `hours` for a period with no work logs at the site, when the owner submits, then the no-hours copy shows and the sheet stays open.
- Given a viewer with `sales.day_close.read` but without `sales.tips.payout` at 1440, when they open the page, then the balances show and no pay control is rendered.

## Screens
- `/finance/tips` at 390, 768, 1440 (layout: [m6-layouts/tips-payout](../../ui/m6-layouts/tips-payout.md))
- Confirmation and result dialogs at 390, 1440 (same layout)
- Storybook: `none yet`

## Open questions
- Should v1 include the shared pool (equal and hours) and cash to one person, with food (in kind) deferred? Recommended default: yes, shared and cash in v1; food deferred to a later slice, because the API supports it but the rules for the meal flow are not yet specified.
- Should a cash payout to one person ever be partial? The decision log of 2026-12-05 asks for an amount input. Recommended default: no; the whole balance only, the API limit. A partial amount needs an API change.
- Should the page show paid amounts per person? Recommended default: no for v1 (G16); show the owed balance only.
- Should tips follow the #1105 whole-Toman rule (G15)? Recommended default: yes; the API refuses fractions, and the shared split works in whole Toman.
- Should the hours split be previewed (G14) before commit? Recommended default: yes, once a preview route exists; until then the result shows the amounts after commit.
