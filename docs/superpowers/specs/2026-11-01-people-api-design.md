# People API Design

**Status:** Spec — awaiting owner acceptance
**Date:** 2026-11-01
**Product:** Fryto Ops — People (payroll & KPI)
**Plan:** implementation becomes its own plan (`docs/superpowers/plans/…-people-api.md`) once this spec is accepted. Nothing here is built yet.

## Purpose

People is the last product domain whose own records — employees, pay terms, KPI rubrics and evaluations — live only in one browser's `localStorage`; the payroll math runs in the web bundle. This spec moves all of it to PostgreSQL and one server-authoritative calculator, with salary restricted to Admin and Developer.

## Decisions

### Owner decisions (do not reopen)

| # | Decision | Consequence |
| --- | --- | --- |
| O1 | Salary and payroll are visible to **Admin and Developer only** | Supervisor and Staff get `403` on every People endpoint, including the employee roster. There is no field-level hiding: the roster itself is admin-only. |
| O2 | KPI evaluations are **monthly per employee** | One evaluation per employee per calendar month, matching `EmployeeEvaluation` (`packages/people/src/domain/types.ts:46-50`). Not per shift, not per week. |
| O3 | Employees are **local Fryto records** with an **optional Orbit subject** | `employees.orbit_subject` is nullable and unique when set. Staff without an app account can be paid. People grants no app access; Team and role assignment are unchanged. |

### Spec-proposed decisions (accepted unless the owner objects)

| # | Decision | Why |
| --- | --- | --- |
| P1 | `employment_terms` is effective-dated by month and append-only once its month is locked | A past period re-reads the term that was in force; no rewriting history. |
| P2 | `kpi_rubrics` is versioned by `effective_from` month | A cap change starts a new version; past months use the old one. |
| P3 | Period locking gets an explicit `pay_periods` table; reopening requires `people.manage` plus a reason | The PRD does not settle locking; a stored lock is the only way to make a closed month auditable. The restaurant owner is an Admin, so Admin must be able to reopen without calling Manova. |
| P4 | Pay rounds half-up with integer arithmetic | Deterministic in Go and identical to the existing JS `Math.round` for non-negative amounts (`packages/people/src/domain/payroll.ts:29`). |
| P5 | No automatic `localStorage` import | Browser storage is per-browser and not a shared source. For one restaurant the roster is small enough to re-enter; dev keeps the Ahmad fixture. |
| P6 | Two permission names: `people.read` and `people.manage` | Salary is admin-only, so a separate pay-read permission separates nothing: every holder has both. Read/write is the split that matters. |
| P7 | Employee has no money columns; all pay fields live in `employment_terms` | One pay history per employee, not two sources. |
| P8 | Pay changes are written to an append-only `pay_audit` table | "Who, when, old and new" for every salary change. |
| P9 | Deductions are `insurance + other` | The code already subtracts both (`payroll.ts:36-46`); the PRD header names only insurance. See open question Q1. |

## Current behaviour

| Claim | Evidence |
| --- | --- |
| People data is keyed `fryto-ops.people.v1`; the plan previously used the wrong label `fryto-store-v3`, which holds only Team's local `users`. | `packages/people/src/storage/repo.ts:9`; `apps/web/src/lib/store.ts:186-210` |
| The People screen loads the browser state on mount and writes on every change. | `apps/web/src/components/people/people-provider.tsx:52-73` |
| With no stored state the screen fabricates a default: Ahmad Salari, the six default categories, and one evaluation for the current month. | `packages/people/src/storage/repo.ts:26-36`; `packages/people/src/domain/defaults.ts:172-223` |
| The current month is `new Date().toISOString().slice(0, 7)`; there is no stored period list. | `people-provider.tsx:48-50` |
| The web computes pay in three places. | `apps/web/src/app/(ops)/people/page.tsx:3,169,223`; `apps/web/src/app/(ops)/people/[id]/page.tsx:4,77` |
| The calculator sums allowances and deductions, computes each category bonus with `Math.round(cap × average)`, and nets `base + allowances + bonus − deductions`. | `packages/people/src/domain/payroll.ts:14-48` |
| The default rubric has six categories and 26 metrics; Learning has one metric and a 500,000 cap. | `packages/people/src/domain/defaults.ts:3-142` |
| The page pretends lists never fail (`isError: false`). | `apps/web/src/app/(ops)/people/page.tsx:73-87` |
| `/people` is gated by `users.staff.manage`, which only Admin and Developer hold. | `apps/web/src/lib/access.ts:41`; `apps/api/internal/modules/identity/permissions.go:57,73`; the supervisor and staff blocks do not include it (`permissions.go:76-87`) |
| The web permission mirror and route matrix assert the same thing. | `apps/web/src/lib/access.test.ts:13-53,75` |
| Team is read-only; roles are assigned in Settings. | `apps/web/src/components/TeamPage.tsx:31`; plan D7 (`…review-hardening.md:36`) |
| Lists are capped at 20 per page by the plan; the shared parser allows 100. | plan `…review-hardening.md:16`; `apps/api/internal/platform/pagination/pagination.go:9-10` |
| `fryto_norm` and `pg_trgm` already exist. | `apps/api/internal/platform/migrations/00015_search_normalisation.sql:9-61` |

## Schema

Next free migration: **`00016_people.sql`** (highest applied is `00015_search_normalisation.sql`). Additive only; no backfill. `fryto_norm` and `pg_trgm` come from 00015 and must not be recreated.

Money is whole Toman: `BIGINT`, never a float, never a decimal string. JSON emits numbers (int64); `_toman` is in every field name.

### `employees`

```sql
CREATE TABLE employees (
  id                  UUID PRIMARY KEY,
  orbit_subject       VARCHAR(128) UNIQUE
                      REFERENCES fryto_access_subjects(subject_id) ON DELETE SET NULL,
  name_fa             VARCHAR(120) NOT NULL DEFAULT '',
  name_en             VARCHAR(120) NOT NULL DEFAULT '',
  position_fa         VARCHAR(120) NOT NULL DEFAULT '',
  position_en         VARCHAR(120) NOT NULL DEFAULT '',
  level               SMALLINT NOT NULL DEFAULT 1 CHECK (level >= 1),
  is_active           BOOLEAN NOT NULL DEFAULT true,
  idempotency_key     VARCHAR(64) UNIQUE,
  created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
  created_by_subject  VARCHAR(128) NOT NULL,
  CHECK (char_length(btrim(name_fa)) > 0 OR char_length(btrim(name_en)) > 0),
  CHECK (orbit_subject IS NULL OR char_length(btrim(orbit_subject)) > 0)
);

CREATE INDEX employees_active_idx ON employees(is_active, name_fa);
CREATE INDEX employees_name_fa_trgm_idx ON employees USING gin (fryto_norm(name_fa) gin_trgm_ops);
CREATE INDEX employees_name_en_trgm_idx ON employees USING gin (fryto_norm(name_en) gin_trgm_ops);
CREATE INDEX employees_position_fa_trgm_idx ON employees USING gin (fryto_norm(position_fa) gin_trgm_ops);
CREATE INDEX employees_position_en_trgm_idx ON employees USING gin (fryto_norm(position_en) gin_trgm_ops);
```

`UNIQUE` on a nullable column allows many `NULL`s, so unlinked employees are fine. `ON DELETE SET NULL` unlinks an identity without deleting payroll history. No employee delete: deactivate instead.

### `employment_terms`

```sql
CREATE TABLE employment_terms (
  id                    UUID PRIMARY KEY,
  employee_id           UUID NOT NULL REFERENCES employees(id) ON DELETE RESTRICT,
  effective_from        DATE NOT NULL,
  base_wage_toman       BIGINT NOT NULL CHECK (base_wage_toman >= 0),
  food_toman            BIGINT NOT NULL DEFAULT 0 CHECK (food_toman >= 0),
  housing_toman         BIGINT NOT NULL DEFAULT 0 CHECK (housing_toman >= 0),
  seniority_toman       BIGINT NOT NULL DEFAULT 0 CHECK (seniority_toman >= 0),
  overtime_toman        BIGINT NOT NULL DEFAULT 0 CHECK (overtime_toman >= 0),
  night_toman           BIGINT NOT NULL DEFAULT 0 CHECK (night_toman >= 0),
  holiday_toman         BIGINT NOT NULL DEFAULT 0 CHECK (holiday_toman >= 0),
  child_toman           BIGINT NOT NULL DEFAULT 0 CHECK (child_toman >= 0),
  marriage_toman        BIGINT NOT NULL DEFAULT 0 CHECK (marriage_toman >= 0),
  insurance_toman       BIGINT NOT NULL DEFAULT 0 CHECK (insurance_toman >= 0),
  other_deduction_toman BIGINT NOT NULL DEFAULT 0 CHECK (other_deduction_toman >= 0),
  idempotency_key       VARCHAR(64) UNIQUE,
  created_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
  created_by_subject    VARCHAR(128) NOT NULL,
  updated_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_by_subject    VARCHAR(128),
  UNIQUE (employee_id, effective_from),
  CHECK (effective_from = date_trunc('month', effective_from)::date)
);

CREATE INDEX employment_terms_employee_idx
  ON employment_terms(employee_id, effective_from DESC);
```

Month granularity is deliberate: pay is monthly (O2). A mid-month raise starts the next month; no pro-rating. The term for period `P` is the row with the greatest `effective_from <= P`. While month `P` is open, its term may be corrected in place (audited). Once locked it is immutable (see Period locking).

### `kpi_rubrics`

One row per category per version. Metrics are a JSONB array so a version is created atomically.

```sql
CREATE TABLE kpi_rubrics (
  id                 UUID PRIMARY KEY,
  slug               VARCHAR(40) NOT NULL,
  title_fa           VARCHAR(120) NOT NULL,
  title_en           VARCHAR(120) NOT NULL DEFAULT '',
  max_bonus_toman    BIGINT NOT NULL CHECK (max_bonus_toman >= 0),
  sort_order         SMALLINT NOT NULL DEFAULT 0,
  metrics            JSONB NOT NULL,
  effective_from     DATE NOT NULL,
  created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
  created_by_subject VARCHAR(128) NOT NULL,
  UNIQUE (slug, effective_from),
  CHECK (effective_from = date_trunc('month', effective_from)::date),
  CHECK (jsonb_typeof(metrics) = 'array' AND jsonb_array_length(metrics) > 0)
);

CREATE INDEX kpi_rubrics_effective_idx ON kpi_rubrics(effective_from, sort_order);
```

Each metric element is `{"key":"punctuality","label_fa":"عدم تأخیر","label_en":"Punctuality","sort_order":0}`. Metric `key` is unique within the version and stable across versions. The handler validates keys and non-empty labels; SQL cannot iterate a JSONB array in a `CHECK`.

The rubric for period `P` is the set of rows with the greatest `effective_from <= P`. There is no global "current rubric": a month always resolves one version.

### `kpi_evaluations`

```sql
CREATE TABLE kpi_evaluations (
  id                    UUID PRIMARY KEY,
  employee_id           UUID NOT NULL REFERENCES employees(id) ON DELETE RESTRICT,
  period                DATE NOT NULL,
  rubric_effective_from DATE NOT NULL,
  scores                JSONB NOT NULL,
  created_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_by_subject    VARCHAR(128) NOT NULL,
  UNIQUE (employee_id, period),
  CHECK (period = date_trunc('month', period)::date),
  CHECK (jsonb_typeof(scores) = 'object')
);

CREATE INDEX kpi_evaluations_period_idx ON kpi_evaluations(period);
```

`scores` maps metric `key` to `0`, `0.5` or `1`. The handler rejects any other key or value. `(employee_id, period)` is the natural idempotency key: a `PUT` replaces the score map, so a retry is a no-op.

### `pay_periods`

```sql
CREATE TABLE pay_periods (
  period              DATE PRIMARY KEY,
  status              VARCHAR(10) NOT NULL DEFAULT 'open'
                      CHECK (status IN ('open', 'locked')),
  locked_at           TIMESTAMPTZ,
  locked_by_subject   VARCHAR(128),
  reopened_at         TIMESTAMPTZ,
  reopened_by_subject VARCHAR(128),
  reopen_reason       VARCHAR(200),
  CHECK (period = date_trunc('month', period)::date),
  CHECK (status <> 'locked' OR (locked_at IS NOT NULL AND locked_by_subject IS NOT NULL)),
  CHECK (reopened_at IS NULL
         OR (reopened_by_subject IS NOT NULL AND char_length(btrim(reopen_reason)) >= 3))
);
```

A month with no row is open. Locking inserts or updates the row; reopening sets `status` back to `open` and records who, when and why, while the original `locked_at`/`locked_by_subject` remain as history.

### `pay_audit`

```sql
CREATE TABLE pay_audit (
  id                 UUID PRIMARY KEY,
  employee_id        UUID REFERENCES employees(id) ON DELETE RESTRICT,
  entity             VARCHAR(16) NOT NULL
                     CHECK (entity IN ('employee', 'terms', 'rubric', 'evaluation', 'period')),
  entity_id          UUID,
  action             VARCHAR(16) NOT NULL
                     CHECK (action IN ('create', 'update', 'deactivate', 'reactivate', 'lock', 'reopen')),
  changed_by_subject VARCHAR(128) NOT NULL,
  changed_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
  old_values         JSONB,
  new_values         JSONB
);

CREATE INDEX pay_audit_employee_idx ON pay_audit(employee_id, changed_at DESC);
CREATE INDEX pay_audit_changed_idx ON pay_audit(changed_at DESC);
```

Written in the same transaction as the change. `changed_by_subject` comes from the verified token, never from the request body (`apps/api/internal/modules/identity/identity.go:108-111`). No update or delete path exists in the repository. A no-op writes nothing: a retried `PUT` evaluation with identical scores, or a lock request on an already locked month, produces no `pay_audit` row.

## Permissions

### New names and role matrix

| Permission | Developer | Admin | Supervisor | Staff |
| --- | --- | --- | --- | --- |
| `people.read` | ✅ | ✅ | — | — |
| `people.manage` | ✅ | ✅ | — | — |

- `people.read` covers every People read: roster, terms, rubric caps, evaluations, period pay and audit.
- `people.manage` covers every write: employees, terms, rubric versions, evaluation scores (`PUT`), locking and reopening. It does not imply a read permission; Admin and Developer hold both.
- Admin reopens a locked month with `people.manage` plus a reason; see Period locking. No third permission exists.

### What changes together

1. **`apps/api/internal/modules/identity/permissions.go`** — add the two constants after line 29, add both to `RoleSystemAdmin` (44-61) and `RoleAdmin` (62-75). Do not touch the supervisor block (76-82) or the staff block (83-87).
2. **Migration `00009`** — **no change.** The database constraint lists roles, not permissions: `CHECK (role IN ('developer','admin','supervisor','staff'))` (`00009_four_roles.sql:2-3`). Permissions live only in Go; adding a permission requires no role and therefore no constraint change. Do not add a permission column or table for this.
3. **`apps/web/src/lib/access.ts`** — add `people.read` to `ACCESS_PERMISSIONS` (12-18); change the `/people` rule from `users.staff.manage` to `people.read` (41). `navItem("people", …)` derives its permission from that rule (126-134), so the nav entry follows automatically. `/team` stays on `users.staff.manage` (40).
4. **`apps/web/src/lib/access.test.ts`** — mirror the two new names in `ROLE_PERMISSIONS` (13-53). The `/people` row (75) stays `[true, true, false, false]`, so Supervisor and Staff remain denied.
5. **New module** — `/api/v1/people` registers `identity.Middleware` per route, following `apps/api/internal/modules/inventory/handler.go:26-65` and `apps/api/internal/modules/receipts/handler.go:71-83`.

**What Supervisor loses: nothing.** Supervisor does not hold `users.staff.manage` today (`permissions.go:76-82`), so it already cannot open `/people`; the route test already expects denial (`access.test.ts:75`). Staff also loses nothing. The route-rule change is behaviour-neutral for both.

### Session payload

The session already returns the caller's permission strings (`apps/web/src/lib/auth-client.ts:5-11`; `access.ts:12-18`), so no session shape changes.

## Endpoints

All paths are under `/api/v1/people`. Lists use the shared envelope `{items, page, page_size, total}` (`apps/api/internal/platform/pagination/pagination.go:45-50`).

### List parameters

| Parameter | Rule |
| --- | --- |
| `page` | 1-based |
| `page_size` | `10` or `20`; anything above 20 is `400` (the shared parser allows 100, so People checks the cap itself — plan `…review-hardening.md:16`) |
| `q` | ≤ 200 characters, escaped like receipts (`receipts/handler.go:360-363`), matched through `fryto_norm` with the 0/1/2 prefix/contains/trigram rank (`00015_search_normalisation.sql:57-61`) |
| `sort` | a per-list union; unknown values are `400` |
| filters | per-list, below |

### Employees

| Method | Path | Permission | Request | Response |
| --- | --- | --- | --- | --- |
| GET | `/employees` | `people.read` | `q`, `active=all\|true\|false` (default `true`), `sort=name_asc\|name_desc\|level_asc\|level_desc\|newest`, paging | `{items: Employee[], …}` |
| POST | `/employees` | `people.manage` | `EmployeeInput`, `Idempotency-Key` header | `201 Employee` |
| GET | `/employees/:id` | `people.read` | — | `Employee` |
| PUT | `/employees/:id` | `people.manage` | `EmployeeInput` (including `orbit_subject: null` to unlink) | `Employee` |
| PATCH | `/employees/:id/active` | `people.manage` | `{active: boolean}` | `Employee` |

```json
Employee = {
  "id": "uuid",
  "orbit_subject": "sub_... | null",
  "name_fa": "احمد سالاری",
  "name_en": "Ahmad Salari",
  "position_fa": "کانتر دار",
  "position_en": "Counter Staff",
  "level": 1,
  "active": true,
  "created_at": "2026-11-01T08:00:00Z",
  "updated_at": "2026-11-01T08:00:00Z"
}
```

No money. Search covers `name_fa`, `name_en`, `position_fa`, `position_en`. Linking a subject already linked to another employee is `409`. `Idempotency-Key` is stored on the row: a replay returns the original employee with `200` and creates no second row; the same key with a different payload is `409`.

### Employment terms

| Method | Path | Permission | Request | Response |
| --- | --- | --- | --- | --- |
| GET | `/employees/:id/terms` | `people.read` | `sort=effective_desc\|effective_asc`, paging | `{items: Term[], …}` |
| GET | `/employees/:id/terms/current?period=YYYY-MM` | `people.read` | — | `Term \| 404` (the term in force) |
| POST | `/employees/:id/terms` | `people.manage` | `TermInput`, `Idempotency-Key` header | `201 Term` |
| PUT | `/employees/:id/terms/:termId` | `people.manage` | `TermInput` without `employee_id`/`effective_from` | `Term` |

```json
Term = {
  "id": "uuid", "employee_id": "uuid", "effective_from": "2026-11-01",
  "base_wage_toman": 7288050,
  "allowances": {
    "food": 2200000, "housing": 3000000, "seniority": 500000,
    "overtime": 0, "night": 0, "holiday": 0, "child": 0, "marriage": 0
  },
  "deductions": { "insurance": 1562500, "other": 0 },
  "created_at": "…", "created_by_subject": "sub_..."
}
```

A write whose `effective_from` falls in a locked month is `409`. A second term for the same `(employee, effective_from)` is `409`. A new term may be inserted in any open month, but only if every month from its `effective_from` up to the next term's `effective_from` (exclusive) is open; otherwise it would change a locked period and is `409`. `Idempotency-Key` behaves as it does for employees: a replay returns the original term with `200`; a different payload under the same key is `409`.

### KPI rubrics

| Method | Path | Permission | Request | Response |
| --- | --- | --- | --- | --- |
| GET | `/rubrics` | `people.read` | `effective_from=YYYY-MM` (default: current month) | `RubricVersion` (categories array) |
| GET | `/rubrics/versions` | `people.read` | paging | `{items: {effective_from, category_count, created_at, created_by_subject}[], …}` |
| POST | `/rubrics` | `people.manage` | `RubricVersionInput` | `201 RubricVersion` |

```json
RubricVersion = {
  "effective_from": "2026-11-01",
  "categories": [{
    "slug": "attendance", "title_fa": "حضور و انضباط", "title_en": "Attendance & discipline",
    "max_bonus_toman": 2000000, "sort_order": 0,
    "metrics": [{ "key": "punctuality", "label_fa": "عدم تأخیر", "label_en": "Punctuality", "sort_order": 0 }]
  }]
}
```

`POST` creates a complete version for one month. A replay with the same `effective_from` and identical payload returns the stored version; a different payload is `409`. No partial edits: changing one cap creates a new version. A new version may be created for any open month, but only if every month from its `effective_from` up to the next version's `effective_from` (exclusive) is open; otherwise it would change a locked period and is `409`.

### KPI evaluations

| Method | Path | Permission | Request | Response |
| --- | --- | --- | --- | --- |
| GET | `/employees/:id/evaluations` | `people.read` | `period_from`, `period_to`, `sort=period_desc\|period_asc`, paging | `{items: Evaluation[], …}` |
| GET | `/employees/:id/evaluations/:period` | `people.read` | — | `Evaluation \| 404` |
| PUT | `/employees/:id/evaluations/:period` | `people.manage` | `{scores: {metric_key: 0\|0.5\|1}}` | `Evaluation` |

```json
Evaluation = {
  "employee_id": "uuid", "period": "2026-11",
  "rubric_effective_from": "2026-11-01",
  "scores": { "punctuality": 1, "attendance": 1 },
  "updated_at": "…", "updated_by_subject": "sub_..."
}
```

The server resolves the rubric in force for `period`; a month with no rubric version is `409` ("create a rubric version first"). Score keys must exist in that rubric and values must be `0`, `0.5` or `1`. A write to a locked month is `409`.

### Period pay

| Method | Path | Permission | Request | Response |
| --- | --- | --- | --- | --- |
| GET | `/pay/:period` | `people.read` | `q`, `active=all\|true\|false` (default `all`), `sort=name_asc\|net_desc\|net_asc`, paging | `{period, locked, items: PayRow[], …}` |
| GET | `/employees/:id/pay/:period` | `people.read` | — | `PayRow` |
| GET | `/periods` | `people.read` | `from=YYYY-MM`, `to=YYYY-MM`, paging | `{items: {period, status, locked_at, locked_by_subject}[], …}` |
| POST | `/periods/:period/lock` | `people.manage` | — | `{period, status: "locked", locked_at}` |
| POST | `/periods/:period/reopen` | `people.manage` | `{reason}` (≥ 3 chars) | `{period, status: "open", reopened_at}` |
| GET | `/audit` | `people.read` | `employee_id`, `from`, `to`, paging | `{items: AuditRow[], …}` |

```json
PayRow = {
  "employee_id": "uuid", "period": "2026-11", "locked": false,
  "base_wage_toman": 7288050,
  "allowance_total_toman": 5700000,
  "gross_toman": 12988050,
  "kpi_bonus_total_toman": 5200000,
  "deduction_total_toman": 1562500,
  "net_toman": 16625550,
  "categories": [{ "slug": "attendance", "earned_ratio": 1, "bonus_toman": 2000000 }]
}
```

`earned_ratio` is display-only; the integer `bonus_toman` is authoritative. Pay is always derived on read, never stored. `GET /pay/:period` keeps the shared `items/page/page_size/total` envelope and adds top-level `period` and `locked`. Because every row is derived, that endpoint computes the filtered roster and then sorts/pages in Go; a restaurant roster is tens of rows. Revisit if a multi-site roster makes that expensive.

#### Undefined pay cases

| Case | `GET /pay/:period` | `GET /employees/:id/pay/:period` |
| --- | --- | --- |
| No employment term in force for that month | Employee is omitted: there is no base, so no payable row | `409` "no employment term is in force for this period" |
| No rubric version for that month | `409` "create a rubric version first"; no partial pay is returned | `409`, same reason |
| Employee deactivated after that month | Still appears in that past month; `is_active` gates new work, not history | Returns the row |
| Employee has a term but no evaluation | Appears; every metric scores `0`, so the KPI total is `0` | Returns the row with a zero bonus |

Payroll membership for a month is decided only by having a term in force for that month: no term in force means the employee is omitted from the list and `409` on the single read. Back-dating works — an employee re-entered in November with a term from October appears in October. Locked months stay protected because a term that would affect a locked month is already rejected.

The rubric check runs first: a month with no rubric version returns `409` for the whole request before any row is filtered. The `active` filter therefore defaults to `all` on this endpoint. `active=true` is an explicit "currently active only" view and may hide someone who was paid in that past month.

### Errors

`400` invalid input; `401` no token; `403` missing permission or unassigned account; `404` unknown employee/term/evaluation/period; `409` locked month, duplicate version, duplicate term, subject already linked, missing rubric version, no term in force. Messages follow the existing Fiber error envelope and name the conflicting field; no salary numbers in an error message.

## Payroll math

### Formula (unchanged economics)

```text
allowance_total = food + housing + seniority + overtime + night + holiday + child + marriage
gross           = base_wage + allowance_total
category_bonus  = round_half_up(max_bonus × earned_ratio)
earned_ratio    = sum(score for each metric) / metric_count      // scores ∈ {0, 0.5, 1}
kpi_bonus_total = sum(category_bonus)
deduction_total = insurance + other
net             = gross + kpi_bonus_total − deduction_total
```

This matches `packages/people/src/domain/payroll.ts:14-48`.

### Rounding

`round_half_up` is computed with integers, not floats:

```text
S = sum(2 × score)          // 0, 1 or 2 per metric
C = metric count
bonus = (max_bonus × S + C) / (2 × C)      // integer division, non-negative operands
```

This is exact half-up. Go's `math.Round` gives the same for non-negative amounts, but integer division removes any floating-point tie ambiguity. The current JS uses `Math.round(cap × ratio)` (`payroll.ts:29`); for the fixture below both produce identical values.

### Fixture: Ahmad Salari, Counter Staff, level 1

Terms from `defaults.ts:172-192`; scores from the seed at `defaults.ts:194-223`:

| Category | Cap (Toman) | Scores | Ratio | Bonus |
| --- | --- | --- | --- | --- |
| attendance | 2,000,000 | 6 × 1 | 1.0 | 2,000,000 |
| quality | 3,000,000 | 4 × 1, 4 × 0 | 0.5 | 1,500,000 |
| responsibility | 2,000,000 | 3 × 0.5, 2 × 0 | 0.3 | 600,000 |
| teamwork | 1,000,000 | 3 × 1, 2 × 0 | 0.6 | 600,000 |
| profitability | 1,000,000 | 1 × 0.5 | 0.5 | 500,000 |
| learning | 500,000 | 1 × 0 | 0 | 0 |
| **KPI total** | | | | **5,200,000** |

```text
base            7,288,050
allowances      5,700,000   (2,200,000 + 3,000,000 + 500,000)
gross          12,988,050
kpi bonus       5,200,000
deductions     −1,562,500   (insurance; other = 0)
net            16,625,550   ← the PRD's seeded figure (ops-people-v1.md:15,89)
```

### What moves where

| Today | After |
| --- | --- |
| `calculatePay` in `packages/people/src/domain/payroll.ts:9-49` | `CalculatePay` in the Go People module, called by the pay handlers and by the fixture test |
| Web calls `calculatePay` at `people/page.tsx:3,169,223` and `people/[id]/page.tsx:4,77` | Web reads `PayRow` from `GET /pay/:period`; no client arithmetic |
| `normalizeScore` (`payroll.ts:51-54`) | Server rejects anything outside `{0, 0.5, 1}`; no silent coercion |
| localStorage defaults (`defaults.ts`) | Go dev seed with the same fixture; the TS defaults are removed with the storage layer |

`@fryto/ops-people` has no tests today (`packages/people/package.json:11-14` only typechecks). The Go calculator gets the fixture test in this migration.

## Period locking

The PRD does not settle this (`ops-people-v1.md:170-176`). Proposal:

| Event | Rule |
| --- | --- |
| Lock month `P` | `people.manage`; writes a `pay_periods` row with status `locked`, actor and time; audited |
| Terms resolved by `P` | Immutable after lock; `POST`/`PUT` terms that would change `P` return `409` |
| Rubric version resolved by `P` | Immutable after lock; `POST /rubrics` whose affected range includes `P` returns `409` |
| Evaluation for `P` | Immutable after lock; `PUT` returns `409` |
| Pay read for `P` | Recomputes from the frozen terms, rubric version and evaluation; no snapshot table, because all three inputs are immutable |
| Reopen `P` | `people.manage` (Admin or Developer), reason ≥ 3 characters; sets the month open again and records actor/time/reason; audited |
| Corrections after reopen | Edits go through the normal write path and are audited |

Consequence: a locked month cannot be affected by a later term or rubric change because period `P` always resolves the greatest `effective_from <= P`, and a write whose affected range covers a locked month is rejected. Unlocked months remain editable.

## Migration off `localStorage`

### What exists in browsers today

- Key **`fryto-ops.people.v1`** holds `{schemaVersion: 1, employees, categories, evaluations}` (`packages/people/src/storage/repo.ts:9,26-47`; `types.ts:52-57`).
- If the key is absent, the first load writes only when the user changes something; the screen renders a fabricated Ahmad + default rubric + current-month evaluation (`repo.ts:26-36`; `defaults.ts:194-223`).
- The period defaults to the browser's current month (`people-provider.tsx:48-50`).
- `fryto-store-v3` holds `{users}` only and stays until Team moves (`store.ts:186-210`).

### Why nothing imports automatically

`localStorage` is per browser and per origin. The server cannot read it, and two admins' browsers may hold different rosters. There is no shared truth to merge, and inventing an import would make one browser the authority over payroll.

### Path

1. Apply `00016_people.sql`.
2. Deploy the API.
3. Deploy the web in one release that reads People only from the API and deletes `PeopleProvider`'s storage reads/writes (`people-provider.tsx:52-73`). Remove `savePeopleState`/`loadPeopleState` and the `calculatePay` exports in the same release (`packages/people` stays only until its types are replaced by generated API types). There is no dual-read release, so the screen never shows both. On a People load, if `fryto-ops.people.v1` exists, show a one-time notice: **Export JSON** (download only) and **Discard**; either action removes the key from that browser. The same release removes the key on sign-in for any account without `people.read`, so a browser that never reaches `/people` does not keep salary data; the implementation plan decides how that cleanup stays reachable.
4. Admins export from the notice (or use the sheet), re-enter employees, then create the first rubric version in `/people/config`. A real environment has no rubric until that version exists, so every evaluation and pay read returns `409`. Nothing is seeded there: `cmd/seed` is an explicit development bootstrap (`AGENTS.md:84`), and the Ahmad fixture never goes into a real environment. In dev, `cmd/seed` writes the default rubric and the Ahmad fixture.

The per-browser key means cleanup happens per browser; there is no server-side deletion step.

## Web changes (outline)

| Area | Change |
| --- | --- |
| Data layer | New `apps/web/src/lib/data/people.ts`: TanStack Query keys and hooks over the generated client, one query per list/filter page, mutations invalidating the affected employee, period pay and rubric |
| `/people` | `EntityBrowser` + `EntityDataTable` (already in use at `people/page.tsx:106-262`), but `ListParams` drive the server: `q`, `active`, `sort`, page and remembered page size (10/20). Remove the in-memory filter (`page.tsx:47-58`) and `calculatePay` (`169,223`). Salary column reads `pay.net_toman` from `GET /pay/:period` |
| `/people/[id]` | Load employee, terms, rubric and evaluation from the API; save with mutations. Remove `calculatePay` (`[id]/page.tsx:4,77`). Term edits are keyed by `effective_from`; a locked month shows a read-only state |
| `/people/config` | Rubric editor writes a new version for a chosen month; warns that the version applies from that month forward |
| Period | Held in the URL (`?period=YYYY-MM`) so refresh and back work, matching the Activity filter convention (`AGENTS.md:168`) |
| Failure | Every list and pay block renders `isError` as alert + retry + an em dash, never an empty state (plan `…review-hardening.md:18`). Delete the hardcoded `isError: false` at `page.tsx:73-87` |
| Team | Unchanged and read-only (`TeamPage.tsx:31`; plan D2/D7). People employees are not Team users until linked to a subject; the two lists are never merged |
| Language | People stays Persian (plan D1, `…review-hardening.md:30`). No new English copy is required |

## Security

| Risk | Control |
| --- | --- |
| Salary in a response to an unauthorised caller | Every People route runs the permission middleware before the handler; pay fields are serialised only by `people.read` handlers. Supervisor and Staff receive `403` with no body fields |
| Salary in logs | The observability middleware logs method, route, status, duration and request id only; no bodies, query strings or headers (`apps/api/internal/platform/observability/fiber.go:38-39,95-99`). Do not add body logging to the People module |
| Salary in the activity feed | `/activity` reads `/movements` only (`apps/web/src/lib/data/activity.ts:278-281`); no People row can appear there |
| Unattributed pay changes | `pay_audit` records `changed_by_subject` from the verified token (`identity.go:108-111`), `changed_at`, and `old_values`/`new_values` for terms, rubrics, evaluations and lock/reopen |
| Reopening history | Admin action (`people.manage`) with a reason; audited |
| Stale salary in a browser | The web deletes `fryto-ops.people.v1` on sign-in for any account without `people.read`, so a browser that never reaches `/people` keeps no salary; the implementation plan decides how that cleanup stays reachable |
| Operator spoofing | The subject is never read from the request body; only `identity.Subject(c)` is used |

## Tests

| Test | Where | Asserts |
| --- | --- | --- |
| Permission matrix per endpoint | `apps/api/internal/modules/identity/authorization_integration_test.go`-style table test | Developer and Admin are allowed (stub route returns `204`); Supervisor and Staff get `403`, for every People route and every permission |
| Supervisor and Staff get `403` | same file, explicit rows | `/api/v1/people/employees`, `/pay/:period` and `/employees/:id/terms` return `403`; bodies contain no `toman` key |
| Calculator fixture | `apps/api/internal/modules/people/payroll_test.go` | Ahmad's six category bonuses and `net_toman = 16,625,550`; half-up cases at `.5`; empty evaluation gives `0` bonus, not an error |
| Locked month and reopen | People integration test | term/rubric/evaluation writes in a locked month are `409`; an Admin reopens with `people.manage` and a reason, the edit then succeeds, and both actions write `pay_audit` |
| Web access mirror | `apps/web/src/lib/access.test.ts:13-53,75` | `/people` remains developer/admin only; `/team` unchanged |

Integration tests need `FRYTO_TEST_DATABASE_URL`; they skip in CI without a database (plan `…review-hardening.md:177`). The implementation plan's first step adds a Postgres service to CI, so the locking and audit tests — the payroll rules that matter — actually run instead of skipping.

## Out of scope

- Implementation (this is a spec), payslip PDF/export, bank payment files.
- Attendance ingestion, time clocks, POS/sales links.
- Per-role/level pay matrices beyond one rubric version (open question Q2).
- Iranian tax/insurance filing; only the stored deduction amount is modelled.
- Team changing from read-only; People does not grant app access or roles.
- Anything the PRD excludes (`ops-people-v1.md:30-36,70-75`).

## Open questions for the owner

The PRD header already settles four of its five questions; they are listed as settled so they are not reopened.

| # | Question | Status / recommendation | What it blocks |
| --- | --- | --- | --- |
| S1 | Learning category — include or defer? | **Settled:** PRD header says included with one metric, seed earned 0 (`ops-people-v1.md:13`); the code has it (`defaults.ts:129-141`). Keep the single `learning-progress` metric; only its wording is a placeholder | Nothing |
| S2 | % salary amplifiers | **Settled for v1:** fixed category pools only, amplifiers out (`ops-people-v1.md:12`); the calculator has no amplifier path (`payroll.ts:18-31`). Adding them later is a new rubric field, not a schema rewrite | Nothing now |
| S3 | Exact net rollup | **Settled by the header formula** (`ops-people-v1.md:15`) and reproduced by the fixture. One ambiguity remains — see Q1 | Q1 |
| S4 | Rounding | **Settled:** header uses `Math.round` (`ops-people-v1.md:14`); the server uses exact integer half-up (P4) with the same results | Nothing |
| Q1 | Are "other deductions" subtracted, or only insurance? | **Recommend:** subtract `insurance + other`, as the code does (`payroll.ts:36-46`); `other` defaults to 0, so the fixture is unchanged. PRD header names only insurance | How to treat non-insurance deductions |
| Q2 | Role/level matrices for caps and bases | **Recommend:** one global rubric version and per-employee terms in v1; no matrix. PRD defers it (`ops-people-v1.md:121,176`) | Per-role caps/bases; not the Ahmad fixture |
| Q3 | Period locking (PRD silent) | **Recommend:** the `pay_periods` lock, immutable locked months, and Admin reopen with `people.manage` plus a reason (P3) | Whether a closed month may be corrected at all |
| Q4 | Browser data migration | **Recommend:** no import; manual re-entry plus the one-time export/discard notice (P5) | Whether an import endpoint is needed; nothing if accepted |
| Q5 | Mid-month salary changes | **Recommend:** month granularity, no pro-rating; the change starts next month | Whether pro-rating is ever needed |
