import type { CreateEntryKind } from "../../../lib/entry-rules";
import type { useWizardDraftActions, WizardApiDraft } from "../api/attachments";
import type { TransactionCategory } from "../model/categories";
import type { WizardInstallmentDraft } from "../model/installments";
import type { WizardItemLineDraft } from "../model/purchase-linking";
import {
  type AttachmentRemoval,
  attachmentFromServer,
  effectiveAttachmentCaption,
  effectiveAttachmentKind,
  type WizardAttachment,
} from "../model/transaction-attachments";
import {
  legacyWizardDraftState,
  sanitizeRestoredWizardDraft,
  type WizardDraftState,
} from "../model/wizard-draft-state";
import type { TransactionWizardFields } from "./use-transaction-wizard-fields";
import type { TransactionWizardReceipt } from "./use-transaction-wizard-receipt";
import type { WizardDraftTransport } from "./wizard-draft-coordinator";

/** Forward coordinator transport operations to the latest draft actions ref. */
export function buildDraftTransport(latestRef: {
  current: { actions: ReturnType<typeof useWizardDraftActions> };
}): WizardDraftTransport {
  return {
    create: (body) => latestRef.current.actions.create(body),
    update: (draftId, body) => latestRef.current.actions.update(draftId, body),
    upload: (draftId, body) => latestRef.current.actions.upload(draftId, body),
    patch: (draftId, attachmentId, body) =>
      latestRef.current.actions.patch(draftId, attachmentId, body),
    remove: (draftId, attachmentId, operation) =>
      latestRef.current.actions.remove(draftId, attachmentId, operation),
    post: (draftId, body) => latestRef.current.actions.post(draftId, body),
    discard: (draftId, operation) =>
      latestRef.current.actions.discard(draftId, operation),
  };
}

/** Build a serializable v1 wizard draft state snapshot from live hook state. */
export function buildWizardDraftSnapshot(current: {
  step: 0 | 1 | 2;
  entryType: CreateEntryKind;
  fields: TransactionWizardFields;
  itemLines: WizardItemLineDraft[];
  installmentsEnabled: boolean;
  installments: WizardInstallmentDraft[];
  receipt: TransactionWizardReceipt;
}): WizardDraftState {
  const attachmentState = current.receipt.getSerializableSnapshot();
  return {
    version: 1,
    step: current.step,
    entryType: current.entryType,
    form: { ...current.fields.form.getValues() },
    itemLines: structuredClone(current.itemLines),
    installmentsEnabled: current.installmentsEnabled,
    installments: structuredClone(current.installments),
    defaults: { ...attachmentState.defaults },
    attachments: attachmentState.attachments.map(
      ({ id, kindOverride, captionOverride }) => ({
        id,
        kindOverride,
        captionOverride,
      }),
    ),
    paymentMethodManual: current.fields.paymentMethodManualRef.current,
    paidAtManual: current.fields.paidAtManualRef.current,
  };
}

/** Reconstruct local wizard attachment items from a server draft and saved state. */
export function buildRestoredAttachments(
  serverDraft: WizardApiDraft,
  state: WizardDraftState,
  missingLabel: string,
): WizardAttachment[] {
  const byId = new Map(
    (serverDraft.attachments ?? []).map((item) => [item.id, item]),
  );
  return state.attachments.map((saved) => {
    const stored = byId.get(saved.id);
    return stored
      ? {
          ...attachmentFromServer(stored),
          id: saved.id,
          kindOverride: saved.kindOverride,
          captionOverride: saved.captionOverride,
        }
      : {
          id: saved.id,
          name: missingLabel,
          size: 0,
          mimeType: "application/octet-stream",
          kindOverride: saved.kindOverride,
          captionOverride: saved.captionOverride,
          status: "error",
          error: "attachmentMissingFile",
        };
  });
}

/** Map current receipt attachments into the coordinator's upload/patch view. */
export function mapCoordinatorAttachments(receipt: TransactionWizardReceipt) {
  return receipt.attachmentsRef.current.map((item) => ({
    id: item.id,
    serverId: item.serverId,
    file: item.file,
    localRevision: item.localRevision,
    kind: effectiveAttachmentKind(item, receipt.defaultsRef.current),
    caption: effectiveAttachmentCaption(
      item,
      receipt.defaultsRef.current,
    ).trim(),
  }));
}

/** Return server IDs of removed attachments ready to delete on the server. */
export function pendingRemovedServerIds(
  removals: Map<string, AttachmentRemoval>,
) {
  return [...removals.values()]
    .filter((item) => item.serverId && !item.uploadPending)
    .map((item) => item.serverId!);
}

/** Decode, sanitize against current category toggles, and prepare restored attachments. */
export function prepareRestoredDraft(
  serverDraft: WizardApiDraft,
  categories: readonly TransactionCategory[],
  missingLabel: string,
) {
  const rawState =
    serverDraft.wizard_state ?? legacyWizardDraftState(serverDraft);
  const selectedCategory = categories.find(
    (cat) => cat.id === rawState.form.categoryId,
  );
  const { state, clearedAny, clearAttachments } = sanitizeRestoredWizardDraft(
    rawState,
    selectedCategory,
  );
  const restoredItems = buildRestoredAttachments(
    serverDraft,
    rawState,
    missingLabel,
  );
  const serverMetadata = (serverDraft.attachments ?? []).map((item) => ({
    id: item.id,
    kind: item.kind,
    caption: item.caption ?? "",
    position: item.position,
  }));
  const removedHiddenAttachments = clearAttachments && restoredItems.length > 0;
  return {
    state,
    restoredItems,
    serverMetadata,
    removedHiddenAttachments,
    cleared: clearedAny || removedHiddenAttachments,
  };
}
