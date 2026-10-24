# Receipts module

`internal/modules/receipts` owns predefined receipt categories, purchase
metadata, object references, and CSV reporting. It depends on the platform
database pool, object-store port, and identity middleware through route
composition. It never queries or updates inventory tables.

## Money and purchase time

- Currency is Rial (`IRR`); user entry is in Toman.
- The API stores the exact entered decimal and exact normalized Rial amount in
  minor units (`amount_minor_units`). For now, one Toman equals ten Rials.
- Currency and denomination are normalized tables; future rates are
  effective-dated. No currency conversion runs in the current release.
- `purchase_at` defaults to server time and accepts an ISO instant. Persist UTC;
  the shared UI picker displays/edits in `Asia/Tehran`.

## File lifecycle

The API accepts one PDF, JPEG, or PNG, checks the content signature, and
enforces `RECEIPT_MAX_BYTES` (default 10 MiB). Fiber's request body limit also
includes multipart overhead. Bytes are uploaded to the private environment
bucket using an opaque `receipts/{uuid}` key before metadata is inserted; a
failed upload or database insert triggers best-effort object deletion. Clients never
choose object keys. Downloads stream through an authenticated API route and do
not expose provider URLs. Keep object retention/versioning and recovery
coordinated with PostgreSQL backups.

`ReceiptCreationApplication.Create(ctx, input)` owns private key generation,
storage availability, title/notes limits and filename normalization, upload,
metadata insertion, and cleanup. Its input contains plain purchase fields and
file bytes, without HTTP, database, or storage adapter types. The HTTP handler
parses multipart data, checks file size/content signature and purchase fields,
and maps workflow failures and the created receipt into the existing responses.
Storage availability is checked before title/notes limits, preserving the
existing validation order.

Upload and metadata insertion use the request's `c.UserContext()`, carrying
Orbit trace and correlation values. Cleanup also runs after an upload error
because the provider may have written the object before reporting failure.
It uses `context.WithoutCancel` and a five-second timeout, retaining context
values while allowing cleanup after request cancellation. Deletion errors
remain ignored; a successful metadata insert retains the object, even if
writing the HTTP response later fails. Metadata-only updates remain direct
database operations and do not replace or remove files.

Receipt listing uses the [shared pagination contract](../../internal/platform/pagination/pagination.go)
described in [OpenAPI](../../openapi/openapi.yaml). Filters are `q`
(title, notes, filename), `category_id`, `from`, and `to`. RFC3339 `from` bounds
are inclusive and RFC3339 `to` bounds are exclusive. A date-only `from` starts
at midnight in `Asia/Tehran`; a date-only `to` includes that date by ending at
the next Tehran midnight, exclusively. List rows sort by purchase time,
creation time, then ID, all descending. Count and list queries use the same
filters. CSV export accepts the same filters, ignores `page` and `page_size`,
and streams every matching row in deterministic purchase-time and ID order.

## Export

`receipts.export` protects UTF-8 CSV. The export uses stable headers, UTC
RFC3339 timestamps, exact decimal strings, RFC-compliant quoting, and an
apostrophe prefix for formula-leading text. Import the CSV into Google Sheets
for analysis. Direct Sheets API sync would require a separate OAuth and
credential-storage design.
