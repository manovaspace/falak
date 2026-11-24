> **Historic, not current.** Kept for history only. Current UI rules: [docs/ui/rules.md](../ui/rules.md); owner decisions: [docs/ui/decisions.md](../ui/decisions.md).

# UX and state review, 2026-11-14

> Status: review for the owner. Nothing here is decided. Items marked **fixed**
> shipped with the pull request that added this file.

Method: every tenant route was captured on the demo (`fryto` tenant, developer
persona) at 390, 768 and 1440 px with a script that also recorded touch targets
under 44 px, unnamed controls, console and HTTP errors and axe violations. The
code of each page was read alongside. The console was reviewed from code only
(no staff sign-in available). Dialogs, sheets and wizards were not captured.

## 1. Who each page is for

`PRODUCT.md` names three audiences. No document assigned them to routes; this
table does. "Density" is what the persona can take: staff pages must work
one-handed in seconds; desk pages may ask for more learning.

| Route | Primary persona | Device | Density target | Today |
|---|---|---|---|---|
| `/login` | everyone | phone | minimal | good |
| `/` all modules | everyone | phone | minimal | good; empty space below four tiles |
| `/inventory` | shift staff | phone | minimal, thumb-first | good: four actions first |
| `/inventory/items`, `/locations` | staff and supervisor | phone, tablet | scan list | rows were clipped (**fixed**) |
| `/inventory/history` | supervisor, manager | phone, tablet | filter then scan | opens empty with hidden filter (U3) |
| `/inventory/history/items` | supervisor, manager | phone | picker | full page for a picker (U4) |
| `/inventory/catalog/*` | manager | tablet, desktop | admin table | fine; tabs 40 px high |
| `/inventory/reports` | manager | tablet, desktop | overview | fine |
| `/finance` | manager | any | overview | one tile only (U5) |
| `/finance/expenses` | manager, accountant | phone, desktop | scan then act | rows cramped at 390 px (owner's redesign in progress) |
| `/finance/categories` | manager | desktop | admin table | blocked on demo until the API is deployed |
| `/people`, `/people/staff`, `/payroll`, `/kpi` | owner at a desk | desktop, tablet | dense is acceptable | inconsistent with the rest (U6, U7) |
| `/org/members`, `/roles`, `/audit`, `/brand`, `/plan` | owner, admin | desktop, tablet | advanced | raw ids and English role names (U8, U9); plan is a stub (U10) |
| `/me` | everyone | phone | minimal | small controls (U11) |
| console `/tenants`, `/requests`, `/plans`, `/audit` | Manova staff | desktop | advanced | code review only |

Mismatches worth a decision: `/org/plan` is open to every member but is owner
content; `/inventory/history` serves staff ("my movements") and managers
("everything") with one filter-heavy screen.

## 2. Findings by page

Severity: **A** blocks or misleads, **B** slows or confuses, **C** polish.

| Id | Sev | Page | What is wrong | Recommendation |
|---|---|---|---|---|
| U1 | A | all phone lists | Rows clipped 20 px each side | **Fixed.** Move the fix into the kit (`EntityBrowser` should zero the gutter) |
| U2 | A | `/finance/expenses`, `/finance/categories` | Category requests went out without a token (401) | **Fixed** |
| U3 | B | `/inventory/history` | First visit shows "nothing found with these filters" although the user chose none; the default period is invisible | Show the active period as a chip above the list, and default to the last 7 days when today is empty |
| U4 | B | `/inventory/history/items` | Item filter is a separate page with the module's bottom bar still showing; "done" sits below the fold; "show more (+185)" pages a list that already has search | Full-screen sheet with a sticky confirm button, as `docs/PRODUCT-CONSTRAINTS.md` asks for multi-step flows below `md` |
| U5 | B | `/finance` | A whole page for one tile; no bottom bar although inventory and people have one; Categories is not reachable from it | Until finance has three sections, open expenses directly and put Categories in the expenses filter menu or the page header |
| U6 | B | `/people/staff` | "Add employee" is an inline form inside the list card, with labels touching the card edge; every other list uses one create button and a sheet | Use the shared create button and a sheet |
| U7 | B | `/people/payroll` | Native month input shows "November 2026" in Latin, Gregorian, on a Persian page; empty state says "no employees" with no next step | Jalali month stepper (the reports page already has one); empty state links to "add employee" |
| U8 | B | `/org/members`, `/org/audit` | People are shown as "no name" plus a raw id fragment; audit rows print `subject: <uuid>`; the date collides with the id at 390 px | Show phone number or invited contact when there is no name; never show a raw subject outside a details view; stack date under the title on phones |
| U9 | B | `/org/members`, `/org/roles` | System roles render in English ("Admin", "Supervisor") next to Persian tier badges; the two badge rows (tier and role) look alike | Translate system role names; label the tier ("owner / admin / member") differently from product roles, or merge them (see 4.1) |
| U10 | B | `/org/plan` | "Coming soon" text although the API already returns plan, limits and usage | Render the four meters with used / limit and the "request upgrade" action; this is the page product principle 3 describes |
| U11 | C | `/me` | Language buttons 28 px high, sign-out 40 px, version toggle 23 px; the `dl` structure is invalid for assistive tech; the phone row shows no value | 44 px targets; valid `dl`; show the number or hide the row |
| U12 | C | shell, desktop | Section tabs are 32 px high; fine with a mouse, short for touch laptops and tablets in landscape | 40 px minimum from `lg` |
| U13 | C | `/inventory/history`, `/org/brand` | Secondary buttons 32 px high on phones | 44 px |
| U14 | C | all list pages | axe: `ul` with role-carrying `li` (critical), nested interactive controls in expense rows | Kit fix (KIT-1 in `plans/README.md`) |
| U15 | C | `/org/members` header | "نقش‌های Falak" uses the Latin product name inside Persian copy | "فلک" |
| U16 | C | `/` and module homes | Large empty area under the tiles on phones | Use it for "needs attention" (alerts, unpaid expenses): principle 1 says overview answers that first |

Not reviewed visually: wizards (receive, transfer, consume, waste, adjust),
expense wizard and detail, payment sheets, member invite, role editor, brand
upload states, the console.

### Status after the follow-up pull request (wave 2)

| Id | State |
|---|---|
| U3 | Done: the active period is always shown as a removable chip; the whole chip is the button (44 px hit area). The default period itself is unchanged |
| U4 | Part done (wave 4): the confirm button is pinned above the dock and all controls are 44 px. It is still a page, not a sheet |
| U5 | Open. With `expenses.categories.manage` the home shows two tiles; the single tile was partly a demo-permission effect. `ModuleHomeGrid` is shared with the inventory home, so no redirect was added |
| U6 | Done: one create button opens a full-screen sheet; empty state has the same action |
| U7 | Half done: the empty state links to "add employee". The month control is still Gregorian: payroll periods are stored as Gregorian months, so a Jalali control needs a domain decision first |
| U8 | Half done: audit rows on phones show the action, a short id and the date without overlap. Members still show "no name" plus an id fragment, because the member record carries no phone or email |
| U9 | Done: system roles are translated in members and roles. Tier "مدیر" and role "مدیر" can now sit side by side, which makes option 4.1 more pressing |
| U10 | Done: plan name and four meters with used / limit, progress and near/reached text. Only the "unlimited" state could be seen on the demo |
| U11 | Done except the version toggle (it lives in `packages/versioning`, changed on another branch) |
| U13 | History buttons done; the brand preview samples are illustrations and were left |
| U15 | Done |
| U12 | Done: section tabs and their bar are 44 px from `lg` |
| U14, U16 | Open |
| S3, S4, S6, S7, S8 | Done (S4 keeps two hook instances: the header switcher and the full-screen pickers) |
| S5 | Part done: the web session now knows the `owner` role. Enums in OpenAPI are still open; the generated account-role type has no `owner`, so role-assignment locks do not cover owner targets yet |
| S1, S2, S9 | Open |

## 3. State machines

### Made explicit in this pull request

```mermaid
stateDiagram-v2
    direction LR
    state "Expense lightbox" as L {
        [*] --> loading
        loading --> ready: image loaded
        loading --> error: download failed / image broken
        error --> loading: retry
        ready --> loading: other expense
    }
```

```mermaid
stateDiagram-v2
    direction LR
    state "Invite" as I {
        [*] --> pending
        pending --> accepted: accept
        pending --> revoked: revoke / decline
        pending --> expired: status says so, or now > expires_at
        expired --> pending: resend
    }
```

```mermaid
stateDiagram-v2
    direction LR
    state "Wizard submit" as S {
        [*] --> idle
        idle --> submitting: run()
        submitting --> idle: ok
        submitting --> failed: error
        failed --> submitting: run()
        submitting --> submitting: run() ignored (in-flight ref)
    }
```

### Proposed, not done

| # | Machine | Where | Bad state possible today | Explicit form | Why it waits |
|---|---|---|---|---|---|
| S1 | Expenses overlay stack | `ExpensesPage.tsx:46-52` | payment sheet and void sheet open together; two payment sheets mounted | one `Overlay` union and reducer | expenses are being redesigned on two other branches |
| S2 | Expense wizard pages | `ExpenseWizard.tsx:128-186` | payer and receiver pickers "open" at once; draft rewritten 400 ms after it was cleared | `page` union beside `step`, as `MovementWizard` does | same |
| S3 | Payment sheet submit | `PaymentSheet.tsx:84-132` | close during a slow request, reopen: a second payment is sent with a new idempotency key | shared submit phase that blocks close while submitting | same; highest value of the three |
| S4 | Organization switch | `layout.tsx:94`, `org-picker.tsx`, `workspace-switcher.tsx`, `access-blocked.tsx` | three implementations; an error from one shows on another screen | one `useOrgSwitch()` | shell code; failure states could not be checked visually |
| S5 | Status vocabulary | Go consts, SQL `CHECK`, OpenAPI (`type: string`), TS unions | `owner` role missing from the web `SessionRole`; console repeats label switches | enums in OpenAPI, generated types, one label map per status | touches generated client and three apps |
| S6 | Members overlays | `MembersPage.tsx:101-104` | action sheet and role sheet both set | same pattern as S1 | low value alone |
| S7 | Brand asset | `BrandSettingsPage.tsx:72-110` | upload and remove overlap | `idle / uploading / removing / failed` | low value alone |
| S8 | Employee draft | `people/staff/[id]/page.tsx:51-53` | unsaved edits overwritten when the provider emits | `clean / dirty / saving` | medium confidence |
| S9 | Subscription lifecycle | `entitlements/plans.go` | `suspended` selectable, no effect | transition table enforced in the module gate | product decision (API-2) |

```mermaid
stateDiagram-v2
    direction LR
    state "S1 expenses overlay (proposed)" as O {
        [*] --> none
        none --> detail: open(id)
        detail --> pay: pay
        detail --> void: void(payment)
        pay --> detail: done / cancel
        void --> detail: done / cancel
        detail --> none: close
        none --> quickPay: pay from row
        quickPay --> none: done / cancel
    }
```

## 4. Simpler product: options

1. **Two role systems.** Organization tiers (owner, admin, member) and product
   roles (Owner, Admin, Developer, Supervisor, Staff) both exist; Owner and
   Admin differ by two permissions (`permissions.go`). The members screen shows
   both as look-alike badges. Option: keep tiers for membership only and stop
   presenting "Owner/Admin" as product roles. Cost: a data migration and copy.
2. **Three access layers shown as five errors.** Plan, module toggle and
   permission are separate in code, which is fine; the user needs one of three
   messages: available, ask your owner, upgrade. Cost: copy and error mapping.
3. **English "beta".** Both locales have the same 868 keys. Either call it
   done and fix the few hard-coded Persian strings, or drop the claim.
4. **Finance as a module with one section.** See U5.
5. **Four API processes for one demo.** A rehearsal of the split (ADR-052).
   Option: run one process on the demo and keep the boundary test. Cost: the
   split stops being exercised.
6. **Docs in two places.** Roles, ports and constraints are restated in
   `AGENTS.md`, `README.md`, `apps/api/docs/README.md` and the handbook, and had
   drifted in each. Option: one owner page per fact, links elsewhere.

## 5. Handbook pages still wrong (other repository, not changed)

- `products/falak/overview.md`: console "(planned)"; it is built, not deployed.
- `products/falak/ports.md`: 10103 is used by the console and by web Storybook; neither is registered.
- `products/falak/modules/people.md`: browser copy "imported once, then cleared"; the import was removed.
- `products/falak/modules/inventory.md`: "Manager" role; adjust "under Settings" (it is on the inventory home).
- `products/falak/tenancy-and-access.md` and `PRODUCT.md`: staff sign in with Keycloak; the console takes a pasted token.
