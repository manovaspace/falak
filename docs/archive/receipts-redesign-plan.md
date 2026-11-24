> **Historic, not current.** Kept for history only. Current UI rules: [docs/ui/rules.md](../ui/rules.md); owner decisions: [docs/ui/decisions.md](../ui/decisions.md).

# Plan: redesign the expenses list and detail screens (Falak finance)
> Status (2026-11-14): implemented. Kept for history; the current rules are docs/ui/rules.md.

Status: proposed (2026-11-13). Awaiting approval of the two decisions below.

Code lives in `clients/manova/falak/apps/web/src`:

- **List:** `components/ReceiptsPage.tsx`, `receipts/ReceiptDirectory.tsx`, `receipts/ReceiptRow.tsx`, `receipts/ReceiptsToolbar.tsx`, `receipts/ReceiptListHeader.tsx`.
- **Detail:** `receipts/ReceiptDetailDialog.tsx`, `ReceiptPaymentProgress.tsx`, `ReceiptPaymentsTimeline.tsx`.
- **Status styling:** `lib/receipt-status.ts`.
- **Copy:** `lib/i18n.tsx`.

## What's wrong today

- **List row:** mobile and desktop layouts are two separate blocks in one file, and the title is only `text-xs`. The progress meter prints a percentage, a bar and a hint line in every row, which makes rows tall. The quick-pay `+` sits next to the chevron. The thumbnail leading slot duplicates the document icon in the mockup.
- **Detail:** a centered `max-h-[90vh]` dialog with `p-5`/`space-y-4`. The image block is up to 288px tall. Total, paid and remaining are three stacked rows with the progress meter below. Title and notes sit at the bottom, below the metadata. The footer ("Close", "Record payment") is inside the scrolling content, so on mobile it scrolls out of view.
- **Edit:** the mockup has a "ویرایش فاکتور" button, but `apps/api/openapi/openapi.yaml` has no update endpoint for `/api/v1/receipts/{id}` (only get, payments, void, file). A working edit button needs backend work.

## Decisions needed

1. **Detail container.** Recommended: a full-height sheet on mobile (`max-md` full viewport) with a fixed bottom action bar, keeping the centered dialog on desktop. It keeps the existing open, close and focus-return logic and avoids a new `/finance/receipts/[id]` route (URL state, deep links, back stack). Alternative: a dedicated page.
2. **"ویرایش فاکتور".** Recommended: leave it out of this change and file a separate `triage` issue (API `PATCH`, then an edit mode in `ReceiptWizard`). The bottom bar has a primary "ثبت پرداخت" and a secondary "بستن". No disabled or fake edit button.

## Slices (one Haiku subagent each; Claude reviews every diff)

### S1. Shared receipt presentation (foundation, first)

- Files: `lib/receipt-status.ts`, `ReceiptPaymentProgress.tsx`, `lib/i18n.tsx`.
- Add a `compact` variant of `ReceiptPaymentProgress`: thinner bar (`h-1.5`), percentage and remaining on one line, no `hint` paragraph. Complete is teal, in progress is the primary crimson. Keep the `progressbar` ARIA.
- Unify status chip tones for list and detail: unpaid muted, partial amber, paid teal, overdue crimson (today overdue shares the warning tone).
- Add i18n keys only where needed; Persian copy stays in the existing voice; `fa` and `en` stay in parity.
- Acceptance: `ReceiptPaymentProgress.test.ts` and `receipt-status.test.ts` updated to the new tones; the default (non-compact) variant is unchanged.

### S2. List row redesign

- Files: `receipts/ReceiptRow.tsx`, `ReceiptRow.test.ts`, `receipts/ReceiptListHeader.tsx`, `loading/Skeletons.tsx` (row skeleton dimensions).
- Replace the two layouts with one compact card:
  - Leading: document-icon tile.
  - Line 1: title (`text-sm` semibold, truncated).
  - Line 2: category chip and status chip.
  - Line 3: date with calendar icon.
  - Trailing: amount in red tabular numerals with "تومان", then the compact progress bar, then "N٪ پرداخت شده" and the remaining amount.
- Keep the quick-pay `+` as a 44px touch target with `stopPropagation` and its unique aria-label.
- Keep `role="button"`, `data-row-id` and the keyboard handler untouched; `ReceiptsPage` focus-return depends on them.
- The desktop grid stays aligned with `ReceiptListHeader`; only cell contents change.
- Acceptance: four rows fit a 390×844 viewport.

### S3. Toolbar and add action

- Files: `ReceiptsPage.tsx` (the `EntityBrowser` primaryAction and its class hacks), `receipts/ReceiptsToolbar.tsx`.
- Mobile: one row with the add button (40px circle, still `aria-label`ed), the search field and the filter button.
- Pagination: use the existing `ListResults` pagination, compact (prev, page, next, "صفحه X از Y"). If the compact look needs a change inside `@manovaspace/ui`, it goes through the `shared-library-change` skill, not a product override.
- Acceptance: no new unlabeled controls; toolbar behavior (search debounce, filters, chips) unchanged.

### S4. Detail redesign

- Files: `receipts/ReceiptDetailDialog.tsx`, `ReceiptPaymentsTimeline.tsx`, `ReceiptFile.tsx` if the preview needs it.
- Container: mobile full-height with a header (back chevron, title, close), a scrolling body and a fixed bottom bar. Desktop keeps `max-w-lg`. Padding drops to `p-4`; gaps use 8px steps; the footer moves out of the scroll area.
- Header strip: status chip, due-date chip, overdue badge.
- Document preview: a compact 64–72px tile with view and download actions, replacing the up-to-288px block. Empty state is one line: "عکس ثبت نشده".
- Financial summary: one card with the total, then paid and remaining side by side, then the compact progress bar (replaces three stacked rows).
- Order after the card: payments (compact empty state "هنوز پرداختی…"), 2×2 metadata grid (category, date, uploader, file size), then title and notes.
- Keep first-focus-on-title, `aria-modal`, `onCloseAutoFocus` and lightbox behavior exactly as they are.
- Acceptance: at 390×844 the amount, progress and primary action are visible without scrolling.

### S5. Tests and visual verification (Claude, not a subagent)

- Run from `apps/web`: `bun run typecheck`, `bun run lint`, and the colocated `*.test.ts` tests.
- Browser check at 390, 768 and 1440 px, RTL, light and dark, against the mockup. Check Persian numerals, truncation of long titles, the zero-paid, partial, paid and overdue states, and the loading, empty and error states.
- Deploy to the dev demo only (stop, build, start). Nothing touches production.

## Order, parallelism and git

- S1 first. S2, S3 and S4 touch disjoint files, so they run in parallel after S1.
- Claude owns the branch, commit and PR.
- Backend `PATCH` and the edit flow become a separate `triage` issue.
- If compact pagination needs a kit change, that becomes its own design-system PR first.

## Out of scope

Payment sheets (`PaymentSheet`, `VoidPaymentSheet`), the receipt wizard, the data layer and the API.
