# API platform packages

- `platform/config` validates database, port, auth gateway and JWKS verifier,
  private S3 endpoint/bucket credentials, upload limit, CORS origins, and cookie settings. It never logs
  secret values.
- `platform/database` owns PostgreSQL pool limits, connectivity checks, and
  shutdown through the process root.
- `platform/storage` provides a provider-neutral object-store port and private
  S3-compatible adapter. Expense modules do not build provider URLs or paths.
- `platform/migrations` embeds Goose SQL migrations and checks the current
  schema version before serving traffic. Only `cmd/migrate` applies them.
- `platform/observability` bridges Orbit logger/tracer context to Fiber and
  owns request IDs and an allowlist of request telemetry fields.
- `platform/refs` defines the shared cross-module reference (`Ref`), closed
  link relation constants (`derived_from`, `matches`, `settles`, `reverses`,
  `returns`), `Summary` / `Money`, and the batch `Describer` port
  ([ADR-082](../../../../docs/decisions/082-cross-module-facts.md)).
- `platform/revisions` provides canonical revision actions (including
  `ActionVoided`), `Diff` / `HasDiff`, the transactional `Recorder` (`Lock`,
  `Record` with `FOR UPDATE`, `expected_version` conflict checks returning 409,
  revision append, and version bump), and sensitive-field masking helpers
  (`MaskMap`, `MaskChanges`)
  ([ADR-083](../../../../docs/decisions/083-edit-drafts-history.md)).
- `cmd/server` composes modules, common middleware, health/readiness, and
  graceful shutdown. Domain packages do not depend on Fiber route globals.

Migrations are ordered in one stream for the one `falak` database. The
tables remain module-owned. Development may use Manova's shared PostgreSQL
cluster with a dedicated database and user; production uses product-isolated
PostgreSQL per product and environment.

## Orbit observability and the Fiber boundary

Use `github.com/manovaspace/orbit-kit/observability` for the shared observability
runtime. Its [package documentation](https://github.com/manovaspace/orbit-kit/tree/main/observability)
and exported API comments own the shared API contract; this document describes
Falak's integration.

`cmd/server` configures Orbit after loading service configuration and before
serving requests, using `falak-api` and the API version. It uses the
optional tenant ID, Sentry DSN, and console/OTLP exporter settings as configured
for the deployment. `ConfigFromEnv` reads `DEPLOYMENT_ENVIRONMENT`,
`OTEL_EXPORTER_OTLP_ENDPOINT`, `SENTRY_DSN`, and `TENANT_ID`; its default trace
exporter is console unless the OTLP endpoint is set. Initialization failures
in optional telemetry configuration fall back to the console exporter without
Sentry. An unavailable OTLP collector does not change product readiness.
The signal-driven shutdown path drains Fiber, closes the PostgreSQL pool, then
calls `Shutdown(ctx)` to flush telemetry under the same ten-second deadline.
Startup/listener failures return through cleanup rather than calling
`log.Fatal`, which would skip deferred shutdown. Lifecycle logs use fixed
failure reasons so driver errors cannot disclose connection strings or secrets.

The Fiber bridge lives in `internal/platform/observability`; do not add Fiber
to Orbit. Orbit's `HTTPMiddleware`
accepts `net/http.Handler`, not Fiber handlers, so it cannot be mounted as
Fiber middleware directly. The local adapter extracts W3C `traceparent` and
`tracestate` with `otel.GetTextMapPropagator()`, starts a server span with
Orbit's `Tracer()`, and calls `c.SetUserContext` with the derived context and
generated correlation ID. Request handlers forward `c.UserContext()` to DB,
storage, and HTTP operations; `c.Context()` is the separate fasthttp context
and would lose the span. Expense upload rollback uses `context.WithoutCancel`
with a five-second timeout to preserve correlation while allowing cleanup.
Orbit Auth proxy requests also inject W3C headers and the generated request ID.
The existing DB/S3 clients receive the context; this does not add automatic
SQL or S3 child-span instrumentation.

The adapter invokes the configured Fiber error handler before recording final
response status. It uses Orbit's `Logger()` and logs only the method, route
template, status, duration, and correlation ID; trace/span IDs are provided by
Orbit's log handler. Server errors set the span error status without recording
raw errors. Literal URLs, query strings, request/response bodies, expense
metadata, credentials, cookies, and arbitrary headers/baggage are excluded.
The response `X-Request-ID`, error envelope, and downstream context share the
same generated ID. Keep Fiber request/response access, status mapping, and
health/readiness routes in Falak.

Orbit owns logger/tracer bootstrap, OTel resource configuration and exporters,
optional Sentry capture, and telemetry shutdown. Falak owns Fiber lifecycle and
middleware, HTTP-specific span adaptation, request IDs, and dependency-aware
readiness: `/readyz` must continue checking PostgreSQL and object storage.
Orbit's `HealthHandler` and `ReadinessHandler` are plain `net/http` handlers
with generic payloads and do not replace those product routes. Do not use
`WaitForSignal` alongside the existing Fiber signal/shutdown loop; that would
create competing process lifecycle owners. Orbit Auth remains the owner of
authentication and identity; Falak remains the owner of product role
assignments.

Orbit Observability has no SemVer tag yet; Falak pins the immutable Go proxy
pseudo-version `v0.0.0-20260918121116-350cbc7e6806`. Orbit Auth is pinned at
the released module version `v0.1.1`, whose `go.mod` resolves Notifications
and Observability to immutable module versions. `apps/api/go.mod` has no local
replacements, so `GOWORK=off` builds and the API Docker image do not require
sibling Orbit source checkouts.

## Cross-module references, links, and idempotency (ADR-082)

Cross-module references and links follow [ADR-082](../../../../docs/decisions/082-cross-module-facts.md)
and Money domain model section 12:

- **Shared reference type (`internal/platform/refs`).** `refs.Ref` carries
  `Module`, `Type`, `ID` (UUID), and `Version` (`>= 0`, `0` for immutable
  records). `refs.Relation` is closed to `derived_from`, `matches`, `settles`,
  `reverses`, and `returns`.
- **Indexed source-reference columns.** Any record derived from another module's
  fact stores the source reference as indexed relational columns rather than
  JSON:
  - `source_module text`
  - `source_type text`
  - `source_id uuid`
  - `source_version bigint`
  with an index on `(org_id, source_module, source_type, source_id, source_version)`
  so reverse lookups and source-revision staleness checks stay indexable.
- **Module-owned `<schema>.links` (no shared `public.links`).** Each module
  owns and writes only its own `<schema>.links` table:
  ```sql
  CREATE TABLE <schema>.links (
      org_id          uuid NOT NULL,
      local_type      text NOT NULL,
      local_id        uuid NOT NULL,
      remote_module   text NOT NULL,
      remote_type     text NOT NULL,
      remote_id       uuid NOT NULL,
      remote_version  bigint NOT NULL DEFAULT 0,
      relation        text NOT NULL CHECK (relation IN ('derived_from', 'matches', 'settles', 'reverses', 'returns')),
      created_at      timestamptz NOT NULL DEFAULT now(),
      unlinked_at     timestamptz,
      unlinked_reason text
  );
  ```
  with forced row-level security on `app.org_id` and indexes on
  `(org_id, local_type, local_id)` and
  `(org_id, remote_module, remote_type, remote_id)`. `TestCrossModuleSQLBoundary`
  forbids any shared `public.links` table and any cross-module SQL references to
  another module's `links` or `processed_events` tables.
- **Module-owned `<schema>.processed_events`.** Every event consumer writes its
  own inbox row in the same database transaction as its effect, paired with a
  deterministic derived key (such as `request_id` or `idempotency_key`):
  ```sql
  CREATE TABLE <schema>.processed_events (
      envelope_id  text PRIMARY KEY,
      org_id       uuid NOT NULL,
      processed_at timestamptz NOT NULL DEFAULT now()
  );
  ```
- **Batch drill-down (`Describer.DescribeMany`).** `internal/app.DescriberRegistry`
  groups `refs` by `Module`, makes one `DescribeMany` call per module, preserves
  input order, and enforces caller access under the caller's principal
  (`Accessible: false`, generic label, `Amount: nil`, empty `Status` and `Path`
  when unauthorized). In split-process mode, `refs.HTTPClient` calls the target
  service's internal `POST /internal/refs/describe` route authenticated with the
  shared internal bearer token and carrying `X-Org-ID` and `X-Caller-Subject`.
