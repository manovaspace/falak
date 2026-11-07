# People module

`internal/modules/people` stores an organization's payroll and KPI records: employees, KPI
categories and monthly evaluations. People is a **separately subscribed module**: the
entitlement `people` (not part of `DEFAULT_MODULES`) and the permission `people.manage`
(Owner, Admin and Developer system roles) are both required.

## Storage

One versioned JSON document per organization in `people.org_state` (migration `00035`), in
the shape the web already uses, so the payroll and KPI rules stay in `@falak/people`. Row-level
security forces `org_id = current_setting('app.org_id')` like every tenant table. The document
is replaced as a whole under **optimistic concurrency**: a write names the version it was
based on and is refused when someone else saved first. A relational model can replace the
document later without changing the route.

## Routes

| Route | Answer |
| --- | --- |
| `GET /api/v1/people/state` | `{version, state, updated_by, updated_at}`. Before the first save: `{version: 0, state: null}`. `Cache-Control: no-store`. |
| `PUT /api/v1/people/state` | Body `{version, state}`. `version` is the version last read (0 for none). `200` with the new version, `400` for an invalid document, `409 {error: "version_conflict", current_version}` for a stale write (nothing is changed). |

A disabled module answers `403 {error: "module_not_enabled", module: "people"}` before the
permission check (ADR-045 D8).

## Validation

`Validate` checks only what the server relies on: at most 1 MiB, `schemaVersion` 1, the lists
`employees`, `categories` and `evaluations`, at most 2000 employees, and per employee a
unique id of at most 64 characters, a name, and an optional account `subject` of at most 128
characters. Pay amounts and scores belong to the web's domain model.

## Linking to accounts

An employee may carry `subject`, the Orbit account of the same person. Payroll facts and
access facts then join on one member directory. A worker who never signs in has no `subject`;
an account without a payroll record is not an employee (a contractor, a machine identity).

## Operating

Enable the module for an organization with the operator command (the check constraint on
`entitlements.org_modules` accepts `people`):

```bash
cd apps/api
go run ./cmd/entitlements enable --org <org-id> --module people
```

Disabling it hides the screens and refuses the routes; the stored records stay.

**Rollout for an existing organization.** People used to be available to every organization and
lived in each manager's browser. After this change it is a subscription, so enable it for the
organizations that use it (Fryto, tenant #1) when the change is deployed, or the People entry disappears.
There is no import from the browser: the one-time import of records saved in a browser by an older build
was removed with no migration shim, so those records are not read.
