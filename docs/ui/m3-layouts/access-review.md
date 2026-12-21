---
title: Access review — M3 layout draft
flow_spec: docs/flows/org/access-review.md
routes: [/org/access-review]
status: approved 2026-12-08
---

# Access review (`/org/access-review`)

Layout draft for [docs/flows/org/access-review.md](../../flows/org/access-review.md). Uses `AppShell`, `SegmentedControl`, searchable `Combobox`, `AdaptiveEntityTable` (`RowList` below `lg`, `EntityDataTable` from `lg`), and `Button`.

## Component tree (existing pieces)

- `AppShell`
  - `< lg`: `MobileTopBar` (menu, module icon, `accessReview.title`, shell bell) and `ModuleNavbar`
  - `>= lg`: `Breadcrumb` (`org.title` → `accessReview.title`), `ShellHeader`, `ModuleNavbar`
- Container (`max-w-6xl`)
  - Mode switch: `SegmentedControl` (`بر اساس دسترسی` `permission` · `بر اساس عضو` `member`)
  - Target picker bar:
    - In `permission` mode: searchable `Combobox` (permissions from `GET /api/v1/iam/permissions`) + optional scope `Select` + `Button` «خروجی CSV»
    - In `member` mode: searchable `Combobox` (members from `/api/v1/members`) + `Button` «خروجی CSV»
  - Member summary `Card` (in `member` mode): `display_name`, `status` `ToneBadge` (`active`, `suspended`, `removed`, `disabled`)
  - `AdaptiveEntityTable`:
    - `< lg`: `RowList` (`variant="flush"`) of `Row` cards
    - `>= lg`: `EntityDataTable`
      - `permission` mode Essential: `display_name`, `role_name`, `scope`, `source_type`; Standard (`hidden lg:table-cell`): `expires_at`, `via_implies`
      - `member` mode Essential: `permission`, `role_name`, `scope`, `source_type`; Standard (`hidden lg:table-cell`): `max_amount_minor_units`, `expires_at`, `via_implies`

## Layout at 390, 768 and 1440 px

### 390 px (phone)

```text
AppShell
├── MobileTopBar (menu · «بررسی دسترسی‌ها» · bell)
├── SegmentedControl: [بر اساس دسترسی | بر اساس عضو]
├── Combobox (جستجو و انتخاب دسترسی یا عضو)
├── Optional scope Select · [خروجی CSV]
├── Card Member header (member mode only)
└── RowList (1 column)
    ├── Row: علی رضایی ········ [صندوقدار]
    │        شعبه مرکزی · مستقیم · بدون انقضا
    └── Row: …
```

### 768 px (tablet)

```text
AppShell
├── MobileTopBar
├── SegmentedControl: [بر اساس دسترسی | بر اساس عضو]
├── Controls row: Combobox · scope Select · [خروجی CSV]
├── Card Member header (member mode only)
└── RowList (2-column card grid)
```

### 1440 px (desktop)

```text
AppShell
├── Breadcrumb (سازمان › بررسی دسترسی‌ها)
├── ShellHeader · ModuleNavbar
├── Container (max-w-6xl)
│   ├── SegmentedControl + Combobox + scope Select + [خروجی CSV]
│   ├── Card Member header (member mode only)
│   └── EntityDataTable
│       ├── Essential: نام/دسترسی · نقش · محدوده · منبع
│       └── Standard: سقف مبلغ · انقضا · غیرمستقیم (implies)
```

## Permission gates (`can(permission)` / manifest)

| Element | Gate | Denied / scoped behaviour |
| --- | --- | --- |
| Nav section and `/org/access-review` | `iam.review.read` | Hidden; route shows `NotAllowed` |
| Link to edit assignment on `/org/members` | `iam.assignments.manage` | Link hidden |
| Returned grants | Server site scope | Site manager sees only their permitted sites |

## Empty, loading and error states

- **Initial:** `EmptyState` prompting to choose a permission or member.
- **Loading:** `Skeleton` rows delayed by `SKELETON_DELAY_MS` (`useDelayedLoading`, 150 ms delay so fast responses avoid skeleton flash).
- **Empty:** `EmptyState` (`accessReview.empty`).
- **Error:** `InlineLoadError` with `common.retry`.

## Copy (proposed)

| Key | fa | en |
| --- | --- | --- |
| `accessReview.title` | بررسی دسترسی‌ها | Access review |
| `accessReview.modePermission` | بر اساس دسترسی | By permission |
| `accessReview.modeMember` | بر اساس عضو | By member |
| `accessReview.pickPermission` | انتخاب دسترسی… | Select a permission… |
| `accessReview.pickMember` | انتخاب عضو… | Select a member… |
| `accessReview.viaImplies` | از طریق دسترسی مادر | Via implied permission |
| `accessReview.empty` | دسترسی فعالی با این مشخصات یافت نشد. | No active grants found. |

## Open questions

See [docs/flows/org/access-review.md](../../flows/org/access-review.md#open-questions).
