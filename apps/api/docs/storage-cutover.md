# Storage accounting cutover

This procedure changes storage accounting authority. Run it during a maintenance window. Keep the database and object bucket under the same recovery plan.

The reconciliation command reads source-owned finance, branding, and item-logo inventories. It reads every provisioned organization and the entire environment bucket. It never uploads, rewrites, or deletes an object. Report mode is the default.

## Preconditions

1. Record the deployed revision and a recoverable database backup.
2. Confirm the environment's database and bucket configuration through the existing environment contract. Never copy credential values into an issue or shell output.
3. Stop every writer. This includes all API process modes, operator upload commands, jobs, and any previous binary. A database lock cannot constrain an old binary that does not reserve capacity.
4. Apply the additive storage migrations with the normal migration command.
5. Keep writers stopped until every required organization has an initialized baseline.

Existing object bytes and keys remain unchanged. Reconciliation does not re-encode old receipts. Pending deletions and uncertain uploads retain their capacity charges.

## Inspect and apply

Run these commands from the workspace root. Supply credentials through the established runtime environment.

```bash
GOWORK=off go -C /path/to/falak/apps/api run ./cmd/storage-reconcile
GOWORK=off go -C /path/to/falak/apps/api run ./cmd/storage-reconcile -apply
```

The demo package includes `api/falak-storage-reconcile`. Use the deployed command with the established runtime environment when the host has no Go toolchain:

```bash
/app/api/falak-storage-reconcile
/app/api/falak-storage-reconcile -apply
```

Merging the implementation triggers automatic demo deployment. The release operator must coordinate writer shutdown, migrations, reconciliation, and startup before merging. Packaging the command does not run reconciliation. Existing organizations reject uploads until their baselines initialize.

Use `-org <organization-uuid>` to limit baseline writes to one organization. The command still inventories all provisioned organizations and the entire bucket. This prevents a legacy shared logo from receiving an arbitrary owner.

The JSON report contains inspected sizes, checksums, recorded metadata differences, missing objects, and unknown bucket keys. The command calculates a checksum through a bounded download when the provider does not return a full-object SHA-256. The inspection bound defaults to 64 MiB per object. Use `-max-object-bytes <bytes>` only after reviewing the larger object's provenance. The command duration defaults to 30 minutes and accepts `-timeout`.

Resolve every blocker before apply. Missing referenced objects, unidentified bucket objects, invalid references, inconsistent registry records, and shared legacy logos prevent baseline writes. Keep unknown objects until their owners decide their disposition. Resolve ownership through source-owned metadata and the normal product repair process. Do not delete unknown objects merely to pass this check.

An organization baseline commits its imported records and metering adjustment in one transaction. A failure cannot initialize a partially imported organization. Different organizations commit separately. If a later organization fails, earlier successful baselines remain valid. Rerun the command after resolving the failure.

Repeated apply skips initialized organizations. It does not reset usage after later storage events. The registry inventory recognizes pending deletions and deletion tombstones. Deleted legacy logos cannot return through fallback discovery.

After apply:

1. Check that every expected organization reports `initialized: true` on a fresh report.
2. Check the plan and staff storage totals against retained registry usage.
3. Start only the new binaries and operator commands.
4. Exercise upload, download, replacement, quota refusal, and deletion against controlled tenant data.
5. Check that pending deletion remains charged until the worker confirms deletion.

Metadata differences block apply and require review. The imported baseline uses actual stored bytes after source metadata agrees. Reconciliation does not rewrite finance evidence metadata.

## Recovery

The runtime cleanup worker can cancel an unstarted stale reservation. It can schedule a confirmed uploaded object for deletion when no metadata transaction retained it. Both operations use the registry lock to fence late requests.

An `uploading` or `quarantined` object retains its charge. A timeout, lease expiry, or one missing-object response does not prove that a delayed PUT cannot finish. Stop and fence every possible writer before operator investigation. Preserve the registry record and provider evidence. Resolve the operation through a reviewed repair that proves the upload cannot complete. This command does not automatically clear uncertain uploads.

Retained objects require their source module's removal policy. Posted finance evidence remains retained when the product only removes its visible attachment. Never use registry cleanup to bypass that policy.

## Rollback

Keep writers stopped if baseline validation fails. Restore the database and bucket together when recovery requires a restore. Do not run an old writer after the new lifecycle begins: old writers can overwrite legacy keys and bypass reservations. Prefer a forward repair while the maintenance window remains active. Do not apply the destructive down migration while new lifecycle records or source references depend on it.
