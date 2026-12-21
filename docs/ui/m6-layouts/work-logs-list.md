---
title: Work logs list — M6 layout draft
flow_spec: docs/flows/people/work-logs.md
routes: [/people/work-logs]
status: approved 2026-12-08
---

# Work logs list (`/people/work-logs`)

Layout draft for [docs/flows/people/work-logs.md](../../flows/people/work-logs.md). This is the phone-first screen of M6: a site manager records hours and shifts on a phone, often standing. Kit components only. No money is shown on this screen for any viewer.

## Component tree (kit)

- `ShellHeader` / `MobileTopBar` (experimental), title «ساعت کار»
- `ListPage` (experimental template): `SearchInput` (count in placeholder), `FilterSheet` (month `Select`, site `Select` limited to the caller's sites, engagement type)
- `SegmentedControl`: [ساعتی | روزمزد | همه]
- Day groups: `RowList` (`variant="flush"`) with a day heading per group (Jalali date, `DataValue`)
- `Row` per log: name, site, engagement `Badge`, hours (`DataValue`) or shifts, note (one line)
- `FloatingActionButton` «ثبت ساعت» (below `lg`); `Button` in the header (from `lg`)
- `EntityDataTable` from `lg`: Essential columns name, date, site, quantity; Standard (`lg` only): note, recorded at
- Record sheet: see [work-log-record](work-log-record.md)

## Layout at 390, 768 and 1440 px

### 390 px (phone)

```text
MobileTopBar (menu · «ساعت کار» · bell)
SegmentedControl: [ساعتی | روزمزد | همه]
SearchInput: جستجوی کارمند (۴۲ ثبت)          [فیلتر ⚙]
Day heading: شنبه ۱۶ آذر ۱۴۰۵
RowList
  Row: علی رضایی  [ساعتی]    ۷ ساعت و ۳۰ دقیقه
       شعبه مرکزی
  Row: مریم احمدی [روزمزد]    ۱ شیفت
FAB: ثبت ساعت (44 px min, bottom-end)
```

### 768 px (tablet)

```text
MobileTopBar
Toolbar: SearchInput · [فیلتر ⚙] · [ثبت ساعت]
SegmentedControl
RowList (2-column card grid, day headings span both columns)
```

### 1440 px (desktop)

```text
ShellHeader · ModuleNavbar
Container (max-w-6xl)
  Toolbar: SearchInput · SegmentedControl · filter · [ثبت ساعت]
  EntityDataTable
    Essential: کارمند · تاریخ · مرکز · ساعت یا شیفت
    Standard (lg): یادداشت · ثبت شده
```

## Permission gates

| Element | Gate | Denied or missing behaviour |
| --- | --- | --- |
| Route | `people.work_logs.record` (any site) | Refused: «به این بخش دسترسی ندارید» |
| Rows | site scope of `people.work_logs.record` | Only permitted sites' logs are returned |
| Record action | `people.work_logs.record` at the chosen site | Hidden if no site is permitted |
| Rate action | Not on this screen | See [engagement-rate-set](engagement-rate-set.md) |

## Empty, loading and error states

- **Loading:** `Skeleton` Row placeholders, delayed by `SKELETON_DELAY_MS` (`useDelayedLoading`, 150 ms delay so fast responses avoid skeleton flash).
- **Empty (no logs):** `EmptyState` «هنوز ساعتی برای این ماه ثبت نشده. اولین ثبت را بزنید.» with the FAB.
- **Empty (no hourly or daily staff at the site):** `EmptyState` «کارمند ساعتی یا روزمزدی در این مرکز نیست.» Record action disabled.
- **Empty (filtered):** `EmptyState` «موردی با این فیلتر پیدا نشد.»
- **Error:** `Alert` (destructive) «ساعت‌ها بارگذاری نشد.» with `Button` «تلاش دوباره».
- **Masked:** no money is ever on this screen, so no field is masked. Hours and shifts are visible to any permitted viewer; the rate is never shown here.
- **Refused:** `EmptyState` with «به این بخش دسترسی ندارید».

## Copy (proposed)

| Key | fa | en |
| --- | --- | --- |
| `workLog.title` | ساعت کار | Work logs |
| `workLog.record` | ثبت ساعت | Record time |
| `workLog.count` | {count} ثبت | {count} logs |
| `workLog.hourly` | ساعتی | Hourly |
| `workLog.daily` | روزمزد | Daily |
| `workLog.hoursMinutes` | {hours} ساعت و {minutes} دقیقه | {hours} h {minutes} min |
| `workLog.shifts` | {count} شیفت | {count} shift(s) |
| `workLog.empty` | هنوز ساعتی برای این ماه ثبت نشده. اولین ثبت را بزنید. | No time logged this month. Record the first one. |
| `workLog.noStaffAtSite` | کارمند ساعتی یا روزمزدی در این مرکز نیست. | No hourly or daily staff at this site. |

## Open questions

See [docs/flows/people/work-logs.md](../../flows/people/work-logs.md#open-questions) and the owner review.
