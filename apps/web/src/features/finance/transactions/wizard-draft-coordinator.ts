import { OpsApiError } from "@falak/core";
import type { AttachmentKind } from "../model/transaction-attachments";
import type { WizardDraftState } from "../model/wizard-draft-state";

export type WizardDraftRecord = {
  id: string;
  draft_revision: number;
  wizard_state?: WizardDraftState | null;
};

export type WizardAttachmentRecord = {
  id: string;
  draft_revision: number;
};

export type WizardAttachmentInput = {
  id: string;
  serverId?: string;
  file?: File;
  kind: AttachmentKind;
  caption: string;
  localRevision?: number;
};

type OperationFields = { expected_revision: number; operation_id: string };
export type WizardDraftTransport = {
  create: (body: {
    draft_id: string;
    wizard_state: WizardDraftState;
  }) => Promise<WizardDraftRecord>;
  update: (
    id: string,
    body: OperationFields & { wizard_state: WizardDraftState },
  ) => Promise<WizardDraftRecord>;
  upload: (
    id: string,
    body: OperationFields & {
      attachment_id: string;
      file: File;
      kind: AttachmentKind;
      caption?: string;
      position: number;
    },
  ) => Promise<WizardAttachmentRecord>;
  patch: (
    id: string,
    attachmentId: string,
    body: OperationFields & {
      kind: AttachmentKind;
      caption: string | null;
      position: number;
    },
  ) => Promise<WizardAttachmentRecord>;
  remove: (
    id: string,
    attachmentId: string,
    operation: OperationFields,
  ) => Promise<void>;
  post: (
    id: string,
    body: {
      expected_revision: number;
      posting_key: string;
      attachment_ids: string[];
    },
  ) => Promise<unknown>;
  discard: (id: string, operation: OperationFields) => Promise<void>;
};

type CoordinatorSource = {
  state: () => WizardDraftState;
  attachments: () => readonly WizardAttachmentInput[];
  removed: () => readonly string[];
  uploaded: (id: string, serverId: string, localRevision?: number) => void;
  removedAcknowledged: (id: string) => void;
  status: (
    id: string,
    status: "uploading" | "saved" | "error",
    error?: unknown,
  ) => void;
  saved: (record: WizardDraftRecord) => void;
};

/** Serialize writes and retain each request until the server acknowledges it. */
export class WizardDraftCoordinator {
  private tail: Promise<unknown> = Promise.resolve();
  private pending: (() => Promise<void>) | null = null;
  private pendingAttachmentId: string | null = null;
  private created = false;
  private revision = 0;
  private savedState = "";
  private metadata = new Map<string, string>();
  private frozenPost: {
    expected_revision: number;
    posting_key: string;
    attachment_ids: string[];
  } | null = null;
  private stopped = false;
  private posted = false;

  constructor(
    readonly id: string,
    private transport: WizardDraftTransport,
    private source: CoordinatorSource,
    private uuid: () => string = () => crypto.randomUUID(),
  ) {}

  get postingUnresolved() {
    return this.frozenPost !== null && !this.posted;
  }
  get hasServerDraft() {
    return this.created;
  }
  get serverRevision() {
    return this.revision;
  }

  restore(
    record: WizardDraftRecord,
    metadata: readonly {
      id: string;
      kind: AttachmentKind;
      caption: string;
      position: number;
    }[],
  ) {
    this.created = true;
    this.revision = record.draft_revision;
    this.savedState = record.wizard_state
      ? JSON.stringify(record.wizard_state)
      : "";
    this.metadata = new Map(
      metadata.map(({ id, ...value }) => [id, JSON.stringify(value)]),
    );
  }

  private enqueue<T>(run: () => Promise<T>): Promise<T> {
    const result = this.tail.then(run, run);
    this.tail = result.catch(() => undefined);
    return result;
  }

  private async perform(operation: () => Promise<void>, attachmentId?: string) {
    this.pending = operation;
    this.pendingAttachmentId = attachmentId ?? null;
    await operation();
    this.pending = null;
    this.pendingAttachmentId = null;
  }

  private accept(record: WizardDraftRecord) {
    this.created = true;
    this.revision = record.draft_revision;
    this.source.saved(record);
  }

  private async saveState(state: WizardDraftState) {
    const fingerprint = JSON.stringify(state);
    if (fingerprint === this.savedState) return;
    if (!this.created) {
      const body = { draft_id: this.id, wizard_state: structuredClone(state) };
      await this.perform(async () => {
        this.accept(await this.transport.create(body));
        this.savedState = fingerprint;
      });
    } else {
      const body = {
        expected_revision: this.revision,
        operation_id: this.uuid(),
        wizard_state: structuredClone(state),
      };
      await this.perform(async () => {
        this.accept(await this.transport.update(this.id, body));
        this.savedState = fingerprint;
      });
    }
  }

  private async synchronize() {
    if (this.stopped || this.posted) return;
    if (this.frozenPost)
      throw new Error("Resolve the posting request before editing the draft.");
    if (
      this.pendingAttachmentId &&
      !this.source.attachments().some((a) => a.id === this.pendingAttachmentId)
    ) {
      this.pending = null;
      this.pendingAttachmentId = null;
    }
    if (this.pending) {
      await this.pending();
      this.pending = null;
      this.pendingAttachmentId = null;
    }
    let stateFingerprint: string;
    do {
      const state = structuredClone(this.source.state());
      stateFingerprint = JSON.stringify(state);
      await this.saveState(state);
      for (const attachmentId of this.source.removed()) {
        const operation = {
          expected_revision: this.revision,
          operation_id: this.uuid(),
        };
        await this.perform(async () => {
          await this.transport.remove(this.id, attachmentId, operation);
          this.revision = operation.expected_revision + 1;
          this.metadata.delete(attachmentId);
          this.source.removedAcknowledged(attachmentId);
        });
      }
      const items = [...this.source.attachments()];
      for (let position = 0; position < items.length; position += 1) {
        const item = items[position]!;
        if (
          !this.source.attachments().some((current) => current.id === item.id)
        )
          continue;
        const metadata = { kind: item.kind, caption: item.caption, position };
        const fingerprint = JSON.stringify(metadata);
        if (!item.serverId) {
          if (!item.file)
            throw new Error("The attachment file is unavailable.");
          const body = {
            expected_revision: this.revision,
            operation_id: this.uuid(),
            attachment_id: item.id,
            file: item.file,
            kind: item.kind,
            ...(item.caption ? { caption: item.caption } : {}),
            position,
          };
          await this.perform(async () => {
            this.source.status(item.id, "uploading");
            try {
              const result = await this.transport.upload(this.id, body);
              this.revision = result.draft_revision;
              this.metadata.set(result.id, fingerprint);
              this.source.uploaded(item.id, result.id, item.localRevision);
            } catch (error) {
              this.source.status(item.id, "error", error);
              throw error;
            }
          }, item.id);
        } else if (this.metadata.get(item.serverId) !== fingerprint) {
          const attachmentId = item.serverId;
          const body = {
            expected_revision: this.revision,
            operation_id: this.uuid(),
            ...metadata,
            caption: item.caption || null,
          };
          await this.perform(async () => {
            this.source.status(item.id, "uploading");
            try {
              const result = await this.transport.patch(
                this.id,
                attachmentId,
                body,
              );
              this.revision = result.draft_revision;
              this.metadata.set(attachmentId, fingerprint);
              this.source.uploaded(item.id, attachmentId, item.localRevision);
            } catch (error) {
              this.source.status(item.id, "error", error);
              throw error;
            }
          }, item.id);
        }
      }
      // A removal can happen while its upload waits for a response.
    } while (
      this.source.removed().length > 0 ||
      JSON.stringify(this.source.state()) !== stateFingerprint
    );
  }

  flush(): Promise<void> {
    return this.enqueue(() => this.synchronize());
  }

  post(): Promise<unknown> {
    return this.enqueue(async () => {
      if (this.posted) return;
      if (!this.frozenPost) {
        await this.synchronize();
        const items = this.source.attachments();
        if (items.some((item) => !item.serverId))
          throw new Error("An attachment is not saved.");
        this.frozenPost = {
          expected_revision: this.revision,
          posting_key: this.id,
          attachment_ids: items.map((item) => item.serverId!),
        };
      }
      try {
        const result = await this.transport.post(this.id, this.frozenPost);
        this.posted = true;
        return result;
      } catch (error) {
        // These client errors prove that posting did not commit. Transport and server failures remain ambiguous.
        if (
          error instanceof OpsApiError &&
          [400, 401, 403, 404, 409, 413, 415, 422].includes(error.status)
        ) {
          this.frozenPost = null;
        }
        throw error;
      }
    });
  }

  discard(options?: { force?: boolean }): Promise<void> {
    return this.enqueue(async () => {
      if (this.frozenPost && !options?.force)
        throw new Error(
          "Resolve the posting request before discarding the draft.",
        );
      if (this.created && !this.frozenPost) {
        const operation = {
          expected_revision: this.revision,
          operation_id: this.uuid(),
        };
        await this.perform(() => this.transport.discard(this.id, operation));
      }
      this.pending = null;
      this.pendingAttachmentId = null;
      this.stopped = true;
    });
  }
}
