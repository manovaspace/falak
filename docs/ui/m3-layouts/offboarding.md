---
title: Member offboarding checklist — M3 layout draft
flow_spec: docs/flows/org/offboarding.md
routes: [/org/members]
status: approved 2026-12-08
---

# Offboarding checklist (`/org/members` sheet)

Layout draft for [docs/flows/org/offboarding.md](../../flows/org/offboarding.md). Opens as a `full` `ResponsiveSheet` inside `/org/members` before suspend or remove.

## Component tree (existing pieces)

- `ResponsiveSheet` (`variant="full"`, triggered from `/org/members` row/sheet action)
  - `SheetHeader`: close button, title («تحویل مسئولیت‌های {display_name}»), subtitle (`total_open` open items)
  - `Alert`: info when `total_open == 0` («این عضو مورد بازی ندارد») or warning when `total_open > 0`
  - Checklist `Card` groups (only non-empty groups shown):
    - Petty cash (`petty_cash_accounts[]`): `Checkbox` + `Row` (`label`, `balance_minor_units`, `currency`, `site_id`)
    - Open drafts (`drafts[]`): `Checkbox` + `Row` (`title`, `entered_amount`, `updated_at`)
    - Discrepancies (`discrepancies[]`): `Checkbox` + `Row` (`kind`, `difference`, `unit`, `detected_at`)
    - Cheques / Assets (`cheques[]`, `assets[]`): `Checkbox` + `Row` when non-empty
  - Handover `Card` (when `total_open > 0`):
    - Target member `Combobox` (`to_subject`, active org members)
    - Optional `Textarea` (`reason`)
    - `Button` «تحویل موارد انتخاب‌شده»
  - `SheetFooter` (sticky, secondary first, primary last):
    - `Button` (`variant="outline"`): «بستن»
    - `Button` (`variant="destructive"`): «ادامه به تعلیق» / «ادامه به حذف» → opens `ConfirmDialog` (cancel first, destructive action last)

## Layout at 390, 768 and 1440 px

### 390 px (phone)

```text
ResponsiveSheet (full, 100dvh)
├── SheetHeader (× · «تحویل مسئولیت‌های سارا م.» · ۳ مورد باز)
├── Alert (warning: پیش از تعلیق یا حذف می‌توانید موارد را تحویل دهید)
├── Card تنخواه (Checkbox + Row per account)
├── Card پیش‌نویس‌های باز (Checkbox + Row per draft)
├── Card مغایرت‌های باز (Checkbox + Row per discrepancy)
├── Card تحویل به عضو دیگر (Combobox + Textarea + [تحویل موارد انتخاب‌شده])
└── SheetFooter (sticky): [بستن] | [ادامه به تعلیق]
```

### 768 px (tablet)

```text
ResponsiveSheet (full, max-h min(100dvh, 52rem))
├── SheetHeader
├── Alert
├── Checklist Cards (1 column, 2-column metadata inside each Row)
├── Handover Card (Combobox + Textarea side-by-side)
└── SheetFooter: [بستن] | [ادامه به تعلیق]
```

### 1440 px (desktop)

```text
ResponsiveSheet (full, wide bottom panel)
├── SheetHeader
├── Alert
├── Grid (2 columns)
│   ├── Left: Checklist Cards (تنخواه · پیش‌نویس‌ها · مغایرت‌ها)
│   └── Right: Handover Card (انتخاب عضو جایگزین · دلیل · [تحویل موارد انتخاب‌شده])
└── SheetFooter: [بستن] | [ادامه به تعلیق]
```

## Permission gates (`can(permission)` / manifest)

| Element | Gate | Denied / scoped behaviour |
| --- | --- | --- |
| Offboarding checklist & handover | `iam.members.suspend` | Action hidden; direct call returns structured 403 |
| Scoped items | Caller's site scope | Site manager sees and hands over only items in permitted sites |

## Empty, loading and error states

- **Loading:** `Skeleton` checklist cards delayed by `SKELETON_DELAY_MS` (`useDelayedLoading`, 150 ms delay so fast responses avoid skeleton flash).
- **Empty (`total_open == 0`):** `Alert` «این عضو مورد بازی ندارد» and direct confirm button.
- **Error:** `InlineLoadError` with `common.retry` on load; inline `Alert` on handover failure.

## Copy (proposed)

| Key | fa | en |
| --- | --- | --- |
| `offboarding.title` | تحویل مسئولیت‌ها | Offboarding handover |
| `offboarding.noOpenItems` | این عضو هیچ مورد بازی ندارد. | This member has no open items. |
| `offboarding.pettyCash` | حساب‌های تنخواه | Petty cash accounts |
| `offboarding.drafts` | پیش‌نویس‌های باز | Open drafts |
| `offboarding.discrepancies` | مغایرت‌های ارجاع‌شده | Assigned discrepancies |
| `offboarding.handoverTo` | تحویل به عضو فعال | Hand over to active member |
| `offboarding.handoverSubmit` | تحویل موارد انتخاب‌شده | Hand over selected items |
| `offboarding.proceedSuspend` | ادامه به تعلیق | Proceed to suspend |
| `offboarding.proceedRemove` | ادامه به حذف | Proceed to remove |

## Open questions

See [docs/flows/org/offboarding.md](../../flows/org/offboarding.md#open-questions).
