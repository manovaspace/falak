> **Historic, not current.** Kept for history only. Current UI rules: [docs/ui/rules.md](../ui/rules.md); owner decisions: [docs/ui/decisions.md](../ui/decisions.md).

# Falak web redesign: specification

Status: approved structure "Workspace of modules" (owner, 2026-11-09). Issue manovaspace/falak#183, epic manovaspace/falak#177, decisions in ADR-061. The surface brief and direction contract live in `apps/web/.impeccable/surfaces/apps-web.md`. Product truth: `PRODUCT.md`. Constraints: `docs/PRODUCT-CONSTRAINTS.md`.

Clickable reference for the home: https://claude.ai/artifact/KoLQRkUNCZJiNRtTGxBQPu (tab 3).

## 1. Principles for every screen

- **Kit only.** Every control comes from `@manovaspace/ui` (^1.3). A missing piece is added to the kit (shared-library-change), never copied into the product.
- **Tokens only.** Semantic utilities (`bg-card`, `text-muted-foreground`, `border-border`, `bg-primary`). The tenant palette arrives as token variables; no hex in components.
- **Tenant brand does four jobs:** tenant mark, current navigation item, the one primary action of a screen, progress/usage fills. Nothing else is brand-coloured.
- **State colours carry meaning only:** critical (out of stock, overdue, failed), warning (below threshold, due soon), info (pending, new), success (paid, done).
- **One primary action per screen**, placed in the page header on desktop and as the screen's main button on phone (bottom of a sheet, or the header action).
- **Every list** is cards on phone (< md) and a table from `lg`; same columns, same order, same actions.
- **Every state is designed:** loading (skeleton matching the final layout), empty (what this is + the next step), error (what failed + retry), no permission (who can grant it), module off (who can turn it on), not in plan (request upgrade), plan limit reached (which limit, who can raise it), suspended organization.
- **Persian first:** RTL, Persian digits on Persian pages (kit `persianizeDigits` / `DataValue`), Vazirmatn; English is a full translation, not a fallback.
- **Touch:** 44 px minimum targets; no hover-only affordances; safe-area insets on every edge; the focused input and primary action stay above the keyboard.
- **Motion:** 150–250 ms state changes only (sheet open, toggle, toast). No page-load choreography. `prefers-reduced-motion` respected.

## 2. Information architecture

```
/                         Workspace (home)
/inventory                Inventory space: overview
/inventory/items          Items (balances)            /inventory/items/[id]
/inventory/locations      Locations                   /inventory/locations/[id]
/inventory/history        Movements history           /inventory/history/[id]
/inventory/catalog/[kind] Catalog admin (items, locations, categories, reasons)
/inventory/reports        Reports
/finance                  Finance space: overview
/finance/receipts         Receipts                    /finance/receipts/[id]
/finance/categories       Expense categories
/people                   People space: overview
/people/staff             Staff directory             /people/staff/[id]
/people/payroll           Pay period
/people/kpi               KPI rubric
/org/members              Members and invites
/org/roles                Roles
/org/audit                Access history
/org/brand                Branding
/org/plan                 Plan and usage (+ modules)
/me                       Profile, language, sign out
/invite#<token>           Invite acceptance (public)
```

Old routes (`/activity`, `/receipts`, `/catalog`, `/team`, `/settings/*`, `/profile`, `/reports`) redirect to their new homes.

### Navigation

- **Phone and tablet (< lg):**
  - Top bar (kit `MobileTopBar`, 60 px): on the workspace — tenant mark, tenant name + plan name, notifications, avatar (→ `/me`). Inside a module or org page — back button (to the parent), page title, one header action when the page has one.
  - Bottom dock (kit `MobileBottomTabBar`, floating, 64 px, 16 px inset, safe-area aware): **Workspace**, then the enabled modules in catalog order (at most three; more go to Workspace), then **Me**. The current item uses the brand colour.
  - Inside a module: the module's sections as a `SegmentedControl` (≤ 4) or a horizontally scrolling tab row under the top bar (inventory: Overview, Items, Locations, History; Catalog and Reports from the overview's "more" list).
- **Desktop (≥ lg):** kit `NavRail` on the start side, 248 px: tenant block (mark, name, plan), **Workspace**, group "ماژول‌ها" with each enabled module (a module expands to its sections when current), group "سازمان" with Members, Roles, Access history, Branding, Plan; footer with seat usage meter and the signed-in person. Page header (kit `ShellHeader`, 64 px): title, breadcrumbs for nested pages, the page's primary action.
- Org pages are shown to everyone who has a permission for them; Members is visible to every member (read), actions depend on tier.

## 3. Screens

### 3.1 Workspace (home)

Data: `GET /api/v1/modules` (state per module), `GET /api/v1/plan` (usage, when #179 lands), module summary endpoints (`/inventory` dashboard-summary, `/finance` receipts summary, `/people/state`), session.

- Title "فضای کار {tenant}" / "{tenant} workspace"; sub-line "{n} ماژول روشن" (+ "از {m} در طرح شما" when some are off).
- **Module card** (signature component, one per catalog module, catalog order):
  - Header: icon tile (brand tint), module name, one-line description, chevron to the module space (whole header is the link).
  - **On:** three `Stat`s (label, value, critical tint when > 0 for problem figures). Inventory: items, below threshold, entries today. Finance: outstanding (toman, abbreviated), overdue, receipts this month. People: staff, pay period, days to close.
  - Action chips (≤ 3, permission-filtered): Inventory — ورود کالا، انتقال، مصرف (and اصلاح موجودی in the overflow); Finance — فاکتور جدید، پرداخت; People — ثبت ارزیابی. A chip opens the flow as a full-screen sheet on phone, dialog on desktop.
  - **Off (in plan):** dashed card, "در طرح شما هست · خاموش", button "روشن کردن" for holders of `settings.modules.manage`; others see "مدیر سازمان می‌تواند روشن کند".
  - **Not in plan:** dashed card, "در طرح {plan} نیست", button "درخواست ارتقا" (opens a small sheet with an optional note; after sending: "درخواست فرستاده شد" with cancel).
  - **Limit reached:** a warning line inside the card: "سقف کالاهای فعال پر شده ({used}/{limit})" with "ارتقای طرح".
- **Needs attention** (below the cards on every width): one list across modules, most urgent first, each row with severity bar, title, module tag, one action (as in the demo). Empty: "همه‌چیز مرتب است".
- Seat usage line at the end (phone) / in the rail footer (desktop).
- Grid: 1 column < md, 2 columns md–lg, 3 columns ≥ lg.

### 3.2 Module spaces

Common frame: module overview (key figures + recent activity + shortcuts), section lists, detail pages, multi-step flows.

- **Lists** use the kit `EntityBrowser` family (search, filters sheet on phone, sort, page size, `EntityMobileListBody` cards < md, `EntityDataTable` ≥ lg, `Pagination`).
- **Item card** (inventory): logo/avatar, localized name, category, current balance with unit, stock status badge; tap → item detail. No row may spend a full line on a lone chevron.
- **Detail pages:** header with back, title, status, primary action; key figures; tabs for sub-lists (movements, locations, thresholds).
- **Flows** (receive, transfer, consume, waste, adjust, new receipt, payment): kit `Stepper` + full-screen sheet < md, dialog ≥ md; one entity-search pattern (kit `Combobox`/`SearchInput` with result cards); review step before submit; success toast with "undo" where the API supports void.
- Finance receipts: list with payment progress, detail with payments timeline, payment and void sheets.
- People: staff directory, employee detail with pay breakdown and KPI scores, pay period, KPI rubric.

### 3.3 Organization

- **Members** (`/org/members`): list from `GET /api/v1/members` — avatar initial, name (or "بدون نام" muted with the subject's short id), tier badge (owner/admin/member), status (active/suspended), Falak roles as chips. Search; filter by tier/status. Row actions by authority: change tier (owner only for admin/owner), suspend, remove (confirm with the person's name; last-owner refusal message), manage Falak roles (opens the existing assignment editor as a sheet).
  - **Invite** (primary action): sheet with phone (kit `MsisdnInput`, E.164), tier (`SegmentedControl`, admin/owner only for owners), optional Falak role. Result: the invite link shown once with Copy and Share, plus "the link works for 7 days". Pending invites list with resend (rotates) and revoke.
- **Roles**, **Access history**, **Branding**: existing behaviour, redesigned in the same frame.
- **Plan** (`/org/plan`): plan name, each limit with a usage meter (used / limit, critical at ≥ 100 %, warning at ≥ 80 %), modules list with their state and the same on/off/request controls as the workspace, open requests.

### 3.4 Invite acceptance (`/invite#<token>`, public)

Tenant-branded single card: organization mark and name, "شما به {org} دعوت شده‌اید به عنوان {tier}", expiry. Signed in with the invited number → "پیوستن"; signed in as someone else → explain and offer sign-out; no account → display name + password (≥ 8) + confirm → "ساخت حساب و پیوستن"; existing account → sign in then join. Invalid/expired/used → one neutral message "این دعوت دیگر معتبر نیست؛ از مدیر خود لینک تازه بخواهید". The token stays in the URL fragment and in memory only ([ADR-061 section 5](../decisions/061-falak-platform-administration.md)); `Referrer-Policy: no-referrer`; token never stored.

### 3.5 Staff console (`apps/console`, desktop first)

Neutral Falak branding, English and Persian, Keycloak staff sign-in. Rail: Tenants, Requests, Plans, Audit. Tenants list (search, status, plan, modules, members, created) → tenant detail (profile and slug, plan and modules with overrides, usage meters, members and invites read-only + re-invite owner, branding preview, audit). Provision tenant (name, slug, owner phone, plan → owner link once). Suspend/reactivate with reason. Every write asks for a reason in a confirm sheet. No role editor.

## 4. Kit map

| Pattern | Kit component |
| --- | --- |
| Desktop rail | `NavRail`, `NavTree` |
| Phone top bar / page header | `MobileTopBar`, `ShellHeader`, `Breadcrumb` |
| Bottom dock | `MobileBottomTabBar` |
| Module card | `Card` + `Stat` + `Button` (chips: `Button variant="outline" size="sm"`) + `Badge` |
| Off / not-in-plan card | `Card` (dashed variant — add to kit if missing) + `Button` |
| Attention list | `Card` + list rows (add `ListRow` to kit if missing) |
| Lists | `EntityBrowser`, `EntitySearchField`, `EntityFilterBar`, `EntityMobileListBody`, `EntityDataTable`, `Pagination` |
| Flows | `Stepper`, `Sheet` (full-screen < md), `Dialog` (≥ md), `Combobox`, `SearchInput`, `DecimalInput`, `AmountInput` |
| Forms | `Field`, `Input`, `MsisdnInput`, `SegmentedControl`, `Select`, `Switch` |
| Confirmations | `ConfirmDialog`, `HoldToConfirmButton` for destructive staff actions |
| Feedback | `toast` / `Toaster`, `EmptyState`, `Skeleton`, `Alert` |
| Numbers | `DataValue`, `Stat`, `persianizeDigits` |
| Permissions | `PermissionGate` |

Known kit gaps (manovaspace/design-system#77, #78): `Field` error wiring, `Combobox` button-trigger mode. Add a dashed `Card` variant and a `ListRow` if the kit lacks them, through the kit.

## 5. Copy (key strings)

| Key | fa | en |
| --- | --- | --- |
| workspaceTitle | فضای کار {tenant} | {tenant} workspace |
| modulesOn | {n} ماژول روشن | {n} modules on |
| moduleOffInPlan | در طرح شما هست · خاموش | In your plan · off |
| moduleTurnOn | روشن کردن | Turn on |
| moduleAskOwner | مدیر سازمان می‌تواند روشن کند | An owner can turn this on |
| moduleNotInPlan | در طرح {plan} نیست | Not in the {plan} plan |
| requestUpgrade | درخواست ارتقا | Request upgrade |
| requestSent | درخواست فرستاده شد | Request sent |
| needsAttention | نیاز به توجه | Needs attention |
| allClear | همه‌چیز مرتب است | All clear |
| inviteMember | دعوت عضو | Invite member |
| inviteLinkOnce | این لینک را برای {phone} بفرستید. تا ۷ روز معتبر است. | Send this link to {phone}. It works for 7 days. |
| inviteInvalid | این دعوت دیگر معتبر نیست؛ از مدیر خود لینک تازه بخواهید. | This invitation no longer works. Ask your manager for a new link. |
| limitReached | سقف {limit} پر شده ({used} از {max}) | {limit} limit reached ({used} of {max}) |
| lastOwner | آخرین مالک سازمان را نمی‌توان حذف کرد. | The last owner can't be removed. |

Empty states keep the product's playful Persian voice with a next step (the Mazandarani line for an empty location stays).

## 6. Verification for every screen

390, 768 and 1440 px; light theme; RTL and LTR; keyboard-only pass; axe clean; no horizontal scroll at 390; screenshots reviewed before merge.
