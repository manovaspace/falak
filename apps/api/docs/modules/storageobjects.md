# Organization object storage

The `storageobjects` module owns object lifecycle records, upload capacity, and durable deletion work. `platform/storage` owns provider calls. Consumers use the module facade and never query its tables.

## Capacity and retained usage

`CapacityUsage` counts every object except a deleted object. Reservations and uncertain uploads therefore consume capacity. `Usage` counts objects that entered retained usage and still occupy storage. Retained objects pending deletion remain charged.

The service reserves normalized output bytes before upload. It checks the existing entitlement port while it holds the organization's account lock. This lock exists without a subscription. Null limits and organizations without subscriptions retain their existing unlimited behavior.

`Reserve` requires an initialized account. Migration and reconciliation callers import legacy metadata, then call `InitializeTx` in the same transaction. Initialization records the retained baseline through the injected meter port. Old writers must stop during cutover because they do not honor reservations.

## States

- `reserved`: capacity exists, but no upload attempt started.
- `uploading`: one attempt can write the immutable object key.
- `uploaded`: the provider returned success and consumed the expected bytes.
- `retained`: the owner's metadata transaction attached the object.
- `pending_delete`: the object waits for durable deletion. Its charge remains.
- `quarantined`: upload completion is uncertain. Its charge remains.
- `deleted`: deletion succeeded, or an unstarted reservation was abandoned.

A ticket includes the object identity, immutable key, organization, and attempt token. Every operation checks the request organization against the stored record. An operation ID is unique within its organization. The same input fingerprint returns the existing ticket before quota admission. Changed fingerprints return a conflict. Deleted rows remain as replay tombstones.

The service never repeats an ambiguous PUT. The S3 adapter permits one physical PUT attempt per call and disables SDK retries for writes. Safe read operations retain the default retry policy. An identical concurrent request receives `ErrInProgress` while the first upload runs. A failed PUT enters quarantine. A process exit can leave an `uploading` row. Both states retain capacity. A timeout, expired lease, or missing-object observation does not prove that a delayed PUT cannot complete.

`LookupOperation` reads the request organization's original object metadata before a consumer normalizes a retry. It accepts operation IDs of at most 200 characters. Missing operations return `ErrNotFound`. The lookup never grants abandonment ownership.

## Owner transactions

The caller uploads outside its metadata transaction. `RetainTx` verifies the ticket and attaches its immutable source reference inside that transaction. A rollback leaves the object uploaded and charged for recovery. A retained object cannot bind to another resource.

`RetireTx` schedules deletion inside the transaction that removes or replaces the owner's reference. It accepts safe uploaded or retained objects. It never schedules an uncertain upload. Posted evidence removal must retain its object unless the domain retention policy permits deletion.

`Abandon` releases an unstarted reservation without provider calls. It schedules a confirmed uploaded object for deletion. It preserves retained objects. It quarantines an active upload rather than deleting bytes that can still arrive.

## Locks and provider calls

Reservation transactions lock the account, then the subscription through the entitlement port, then object records. Owner transactions lock their domain owner, then object records, then metering records. They never acquire the account lock after an owner lock. Cleanup locks object records and then metering records. Cleanup never locks domain owners.

Provider calls run outside database transactions. Deletion workers claim work through short transactions with claim tokens. Claims expire after five minutes so another worker can retry after a crash. The provider deletion and acknowledgement are idempotent. A failed deletion or acknowledgement preserves the charge. A successful acknowledgement releases retained usage once through a stable event ID.

Call `ProcessDeletes` with one organization in context. Background composition must enumerate organizations through existing source-owned ports. The runtime role cannot scan forced tenant tables without tenant context.

## Metering and imports

The injected `MeterWriter` records retained deltas and baselines inside the lifecycle transaction. Retention uses `storage:<object-id>:retained`. Deletion uses `storage:<object-id>:deleted`. Initialization uses `storage:baseline:<org-id>:<version>`.

`ImportTx` records inspected legacy object metadata without provider calls. It preserves the legacy key and source reference. Repeated imports must match the stored metadata. Reconciliation must report missing or ambiguous objects before initialization. This module does not assign shared legacy objects to arbitrary tenants or delete unidentified objects.

The input fingerprint describes original request bytes and fields. The checksum, size, media type, filename, and normalizer version describe stored output. Consumers must validate incoming checksums before normalization. Existing evidence remains unchanged.
