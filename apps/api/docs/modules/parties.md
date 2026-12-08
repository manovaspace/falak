# Parties module

`internal/modules/parties` owns the organization's core party directory
([ADR-081](../../../../docs/decisions/081-parties.md)).

## Ownership

- Schema `parties` holds five tenant-isolated tables under forced row-level
  security (`app.org_id`):
  - `parties.parties` (`kind`: `person|organization`, identity/tax/contact fields,
    optional explicit `user_subject`, optimistic `version`, `is_active`, `extras`).
  - `parties.party_roles` (`role`: `staff|supplier|customer|landlord|owner|courier|authority`, optional `since`/`until`).
  - `parties.party_payment_details` (`kind`: `card|iban|account`; immutable by
    database trigger — edits insert a replacement row and deactivate the old row).
  - `parties.engagements` (`type`: `full_time|part_time|hourly|daily|contractor|intern|partner`,
    optional `site_id` referencing `structure.sites`, optional social-insurance metadata).
  - `parties.party_revisions` (append-only revision history via `revisions.Recorder`).
- `parties` is a core module (not gated on a paid plan entitlement), matching
  `identity`, `structure` and `branding`.
- Permissions registered in the catalog:
  - `parties.read` (org or site scoped; reading parties, payment details, revisions and exports)
  - `parties.names.read` (org or site scoped; the name-only lookup at `GET /api/v1/parties/lookup`, which returns names, kinds, roles and status and never contact, identifier or payment fields). The `accountant` and `cashier` templates hold it, and `parties.read` implies it (#1106).
  - `parties.write` (org or site scoped; creating/updating parties, roles, engagements and explicit member linking)
  - `parties.merge` (org scoped; merging duplicate party records)
  - `parties.sensitive.read` (org scoped; unmasked `national_code`, `card`, `iban`)
  - `parties.payment_details.manage` (org scoped; adding, replacing and deactivating immutable payment details)

## Sensitive-Field Masking & Linking

- Callers without `parties.sensitive.read` receive last-4 masked values (`****1234`)
  for `national_code`, `card`, and `iban` across party lists, details,
  payment-detail lists, revisions (snapshots and field diffs), CSV exports, and
  `refs.Describer`.
- `parties.user_subject` is never inferred from a matching phone number or email.
  It is set only by accepting an invitation that carries `party_id` or by an
  explicit manager link action (`POST /api/v1/parties/{id}/link`). Direct
  invitations without `party_id` create one `staff` party upon acceptance.

## Ports & Boundaries (ADR-052, ADR-082)

- Other modules never query `parties.*` SQL directly.
- Cross-module reference rendering uses `refs.Describer` (`Module: "parties"`).
- `parties` validates `engagements.site_id` through `SiteReader` (`structure.Port`)
  without querying `structure.sites` SQL.
- `identity` links/creates member parties through `identity.PartyLinker` (wired by `app`).
- This is a one-release mirror. Provider and account writes (`/api/v1/providers`, and
  `/api/v1/accounts` for distinct holders) mirror into `parties` inside the same database
  transaction. Edits made through `/api/v1/parties` are **not** copied back to
  `expenses.providers`. During this alias window, expense lists still read the provider
  names stored on `expenses.providers`.

## People employees

`SyncEmployeePartyTx` and `DeactivateEmployeePartyTx` are the write path the People module
uses (through its port, inside the People transaction). They keep one employee's staff party and
full-time engagement in step with the People document, and find the party first by the stored
link, then by the account subject.

- A party is changed only as far as its employee owns it. The name and active flag follow the
  employee only when the party has no active role other than staff (Tehran date, as the role
  list uses) and no account subject. A party with a subject or another active role keeps its
  name, and its active flag is never set false by People.
- An employee without a subject never clears the party's subject. Deactivation and removal never
  clear it either.
- A non-empty subject sets or changes the party's subject. It returns `ErrEmployeeSubjectLinked`
  when another party holds it.
- The engagement always follows the employee's position and active flag.

Callers outside People do not use these functions.

## API Routes

| Method | Path | Permission | Purpose |
| --- | --- | --- | --- |
| `GET` | `/api/v1/parties` | `parties.read` | List parties with `q`, `role`, `kind`, `site_id`, `include_inactive` |
| `GET` | `/api/v1/parties/export.csv` | `parties.read` | Spreadsheet-safe UTF-8 CSV export |
| `GET` | `/api/v1/parties/lookup` | `parties.names.read` or `parties.read` | Name-only lookup for pickers: `q` (display name only; Persian and Arabic letter variants match alike), `type`, `role`, `site_id`, `engagement_type` (`hourly` or `daily`; other values are `400 invalid_filter`; with `site_id` the same active engagement must match both), `limit` (default 20, max 50). Active parties only. Returns `{items: [{id, name, type, roles, status}]}` and no other field. Without `site_id` a site-scoped caller gets org-wide names, as the list does |
| `POST` | `/api/v1/parties` | `parties.write` | Create a party with optional initial roles, payment details and engagements |
| `GET` | `/api/v1/parties/{id}` | `parties.read` | Fetch one party with roles, payment details and scoped engagements |
| `PATCH` | `/api/v1/parties/{id}` | `parties.write` | Update party attributes under `expected_version` concurrency |
| `POST` | `/api/v1/parties/{id}/link` | `parties.write` | Explicitly link a party to an Orbit `user_subject` |
| `POST` | `/api/v1/parties/{id}/merge` | `parties.merge` | Merge `source_party_id` into `{id}` and deactivate source |
| `POST` | `/api/v1/parties/{id}/roles` | `parties.write` | Add or update a role on a party |
| `DELETE` | `/api/v1/parties/{id}/roles/{role}` | `parties.write` | Remove a role from a party |
| `GET` | `/api/v1/parties/{id}/payment-details` | `parties.read` | List payment details (active by default) |
| `POST` | `/api/v1/parties/{id}/payment-details` | `parties.payment_details.manage` | Add an immutable payment detail |
| `PUT` | `/api/v1/parties/{id}/payment-details/{detailId}` | `parties.payment_details.manage` | Replace a payment detail by deactivating old row and inserting new row |
| `POST` | `/api/v1/parties/{id}/payment-details/{detailId}/deactivate` | `parties.payment_details.manage` | Deactivate a payment detail |
| `GET` | `/api/v1/parties/{id}/engagements` | `parties.read` | List party engagements within caller's site scope |
| `POST` | `/api/v1/parties/{id}/engagements` | `parties.write` | Add a party engagement |
| `PATCH` | `/api/v1/parties/{id}/engagements/{engagementId}` | `parties.write` | Update a party engagement |
| `GET` | `/api/v1/parties/{id}/revisions` | `parties.read` | List immutable party revisions |
| `GET` | `/api/v1/parties/{id}/revisions/{revision}` | `parties.read` | Fetch one party revision snapshot |
