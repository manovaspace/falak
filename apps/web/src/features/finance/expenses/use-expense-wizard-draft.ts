import { OpsApiError } from "@falak/core";
import { useEffect, useRef, useState } from "react";
import type { CreateEntryKind } from "../../../lib/entry-rules";
import { useI18n } from "../../../lib/i18n";
import { opsApi } from "../../../shared/api";
import type {
  useLatestExpenseDraft,
  useWizardDraftActions,
  WizardApiDraft,
} from "../api/attachments";
import {
  isImageAttachment,
  type WizardAttachment,
} from "../model/expense-attachments";
import type { WizardInstallmentDraft } from "../model/installments";
import type { WizardItemLineDraft } from "../model/purchase-linking";
import {
  hasWizardDraftInput,
  legacyWizardDraftState,
  type WizardDraftState,
} from "../model/wizard-draft-state";
import type { ExpenseWizardFields } from "./use-expense-wizard-fields";
import type { ExpenseWizardReceipt } from "./use-expense-wizard-receipt";
import { WizardDraftCoordinator } from "./wizard-draft-coordinator";
import {
  buildRestoredAttachments,
  buildWizardDraftSnapshot,
  mapCoordinatorAttachments,
  pendingRemovedServerIds,
} from "./wizard-draft-helpers";

/** Own the complete draft snapshot and serialize acknowledged writes. */
export function useExpenseWizardDraft({
  canWriteDrafts,
  latestDraftQuery,
  actions,
  step,
  setStep,
  entryType,
  setEntryType,
  itemLines,
  setItemLines,
  installmentsEnabled,
  setInstallmentsEnabled,
  installments,
  setInstallments,
  dirtyRef,
  fields,
  receipt,
}: {
  canWriteDrafts: boolean;
  latestDraftQuery: ReturnType<typeof useLatestExpenseDraft>;
  actions: ReturnType<typeof useWizardDraftActions>;
  step: 0 | 1 | 2;
  setStep: (value: 0 | 1 | 2) => void;
  entryType: CreateEntryKind;
  setEntryType: (value: CreateEntryKind) => void;
  itemLines: WizardItemLineDraft[];
  setItemLines: (value: WizardItemLineDraft[]) => void;
  installmentsEnabled: boolean;
  setInstallmentsEnabled: (value: boolean) => void;
  installments: WizardInstallmentDraft[];
  setInstallments: (value: WizardInstallmentDraft[]) => void;
  dirtyRef: { current: boolean };
  fields: ExpenseWizardFields;
  receipt: ExpenseWizardReceipt;
}) {
  const { t } = useI18n();
  const [draftId, setDraftId] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);
  const [failed, setFailed] = useState(false);
  const [conflict, setConflict] = useState(false);
  const [postingUnresolved, setPostingUnresolved] = useState(false);
  const [posting, setPosting] = useState(false);
  const mountedRef = useRef(true);
  const hydratedRef = useRef(false);
  const timerRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const coordinatorRef = useRef<WizardDraftCoordinator | null>(null);
  const previewRequestsRef = useRef(new Map<string, Promise<void>>());
  const previewGenerationRef = useRef(0);
  const latestRef = useRef({
    step,
    entryType,
    itemLines,
    installmentsEnabled,
    installments,
    fields,
    receipt,
    actions,
  });
  latestRef.current = {
    step,
    entryType,
    itemLines,
    installmentsEnabled,
    installments,
    fields,
    receipt,
    actions,
  };
  const stoppedRef = useRef(false);
  const conflictRef = useRef(false);

  function snapshot(): WizardDraftState {
    return buildWizardDraftSnapshot(latestRef.current);
  }

  function makeCoordinator(id: string) {
    return new WizardDraftCoordinator(
      id,
      {
        create: (body) => latestRef.current.actions.create(body),
        update: (draftId, body) =>
          latestRef.current.actions.update(draftId, body),
        upload: (draftId, body) =>
          latestRef.current.actions.upload(draftId, body),
        patch: (draftId, attachmentId, body) =>
          latestRef.current.actions.patch(draftId, attachmentId, body),
        remove: (draftId, attachmentId, operation) =>
          latestRef.current.actions.remove(draftId, attachmentId, operation),
        post: (draftId, body) => latestRef.current.actions.post(draftId, body),
        discard: (draftId, operation) =>
          latestRef.current.actions.discard(draftId, operation),
      },
      {
        state: snapshot,
        attachments: () => mapCoordinatorAttachments(latestRef.current.receipt),
        removed: () =>
          pendingRemovedServerIds(
            latestRef.current.receipt.removalsRef.current,
          ),
        removedAcknowledged: (serverId) => {
          const current = latestRef.current.receipt;
          for (const removal of current.removalsRef.current.values()) {
            if (removal.serverId === serverId)
              current.acknowledgeRemoval(removal.id);
          }
        },
        uploaded: (id, serverId, revision) =>
          latestRef.current.receipt.setAttachmentServerId(
            id,
            serverId,
            revision,
          ),
        status: (id, status) =>
          latestRef.current.receipt.updateAttachmentStatus(id, status),
        saved: () => {
          if (mountedRef.current) setDraftId(id);
        },
      },
    );
  }

  function ensureCoordinator() {
    if (!coordinatorRef.current)
      coordinatorRef.current = makeCoordinator(crypto.randomUUID());
    return coordinatorRef.current;
  }

  function reportError(error: unknown) {
    if (!mountedRef.current) return;
    setFailed(true);
    if (error instanceof OpsApiError && error.status === 409) {
      conflictRef.current = true;
      setConflict(true);
    }
  }

  async function flush() {
    if (timerRef.current) clearTimeout(timerRef.current);
    if (!canWriteDrafts || stoppedRef.current)
      throw new Error(t("actionFailedFallback"));
    if (conflictRef.current) throw new Error(t("actionConflict"));
    await latestRef.current.receipt.waitForProcessing();
    if (mountedRef.current) {
      setSaving(true);
      setFailed(false);
    }
    try {
      await ensureCoordinator().flush();
    } catch (error) {
      reportError(error);
      throw error;
    } finally {
      if (mountedRef.current) setSaving(false);
    }
  }

  async function post() {
    if (timerRef.current) clearTimeout(timerRef.current);
    if (conflictRef.current) throw new Error(t("actionConflict"));
    if (mountedRef.current) {
      setPosting(true);
      setFailed(false);
    }
    try {
      await latestRef.current.receipt.waitForProcessing();
      const coordinator = ensureCoordinator();
      await coordinator.post();
      stoppedRef.current = true;
    } catch (error) {
      reportError(error);
      throw error;
    } finally {
      if (mountedRef.current) {
        setPosting(false);
        setPostingUnresolved(
          coordinatorRef.current?.postingUnresolved ?? false,
        );
      }
    }
  }

  async function discardDraft() {
    if (posting || coordinatorRef.current?.postingUnresolved) return false;
    if (timerRef.current) clearTimeout(timerRef.current);
    latestRef.current.receipt.cancelProcessing();
    try {
      await coordinatorRef.current?.discard();
      stoppedRef.current = true;
      return true;
    } catch (error) {
      reportError(error);
      return false;
    }
  }

  function hydrate(serverDraft: WizardApiDraft) {
    previewGenerationRef.current += 1;
    const state =
      serverDraft.wizard_state ?? legacyWizardDraftState(serverDraft);
    fields.form.reset(state.form);
    fields.paymentMethodManualRef.current = state.paymentMethodManual;
    fields.paidAtManualRef.current = state.paidAtManual;
    setEntryType(state.entryType);
    setStep(state.step);
    setItemLines(state.itemLines);
    setInstallmentsEnabled(state.installmentsEnabled);
    setInstallments(state.installments);
    const items = buildRestoredAttachments(
      serverDraft,
      state,
      t("attachmentMissingFile"),
    );
    receipt.hydrateFromServer(items, state.defaults);
    const coordinator = makeCoordinator(serverDraft.id);
    coordinator.restore(
      { ...serverDraft, wizard_state: serverDraft.wizard_state },
      (serverDraft.attachments ?? []).map((item) => ({
        id: item.id,
        kind: item.kind,
        caption: item.caption ?? "",
        position: item.position,
      })),
    );
    coordinatorRef.current = coordinator;
    setDraftId(serverDraft.id);
    dirtyRef.current = false;
  }

  async function reload() {
    if (posting || coordinatorRef.current?.postingUnresolved) return;
    try {
      const record = draftId
        ? await actions.load(draftId)
        : (await latestDraftQuery.refetch()).data;
      if (record) hydrate(record as WizardApiDraft);
      conflictRef.current = false;
      setConflict(false);
      setFailed(false);
    } catch (error) {
      reportError(error);
    }
  }

  async function loadAttachmentFile(item: WizardAttachment): Promise<Blob> {
    if (item.file) return item.file;
    const id = coordinatorRef.current?.id ?? draftId;
    if (!id || !item.serverId) throw new Error(t("attachmentUploadFailed"));
    return opsApi.downloadExpenseDraftAttachmentFile(id, item.serverId);
  }

  async function loadPreview(id: string) {
    if (previewRequestsRef.current.has(id))
      return previewRequestsRef.current.get(id);
    const item = receipt.attachmentsRef.current.find((item) => item.id === id);
    if (!item || item.previewUrl || !isImageAttachment(item)) return;
    const generation = previewGenerationRef.current;
    receipt.setAttachmentPreviewStatus(id, "loading");
    const request = loadAttachmentFile(item)
      .then((blob) => {
        if (!mountedRef.current || generation !== previewGenerationRef.current)
          return;
        if (
          !receipt.attachmentsRef.current.some((current) => current.id === id)
        )
          return;
        receipt.setAttachmentPreviewUrl(id, URL.createObjectURL(blob));
      })
      .catch(() => {
        if (mountedRef.current && generation === previewGenerationRef.current)
          receipt.setAttachmentPreviewStatus(id, "error");
      })
      .finally(() => {
        previewRequestsRef.current.delete(id);
      });
    previewRequestsRef.current.set(id, request);
    return request;
  }

  useEffect(() => {
    mountedRef.current = true;
    return () => {
      mountedRef.current = false;
      previewGenerationRef.current += 1;
      if (timerRef.current) clearTimeout(timerRef.current);
    };
  }, []);

  // Hydration runs once. Query invalidation must not replace local edits.
  // biome-ignore lint/correctness/useExhaustiveDependencies: hydration reads the initial resolved query only.
  useEffect(() => {
    if (hydratedRef.current || latestDraftQuery.isPending) return;
    if (latestDraftQuery.isError) {
      setFailed(true);
      return;
    }
    hydratedRef.current = true;
    if (!dirtyRef.current && latestDraftQuery.data)
      hydrate(latestDraftQuery.data as WizardApiDraft);
  }, [
    latestDraftQuery.isPending,
    latestDraftQuery.isError,
    latestDraftQuery.data,
  ]);

  const snapshotKey = JSON.stringify({
    step,
    entryType,
    itemLines,
    installmentsEnabled,
    installments,
    form: fields.values,
    receipt: receipt.editRevision,
  });
  // biome-ignore lint/correctness/useExhaustiveDependencies: only user values schedule writes, never status or preview acknowledgements.
  useEffect(() => {
    if (
      !dirtyRef.current ||
      !hydratedRef.current ||
      conflictRef.current ||
      stoppedRef.current ||
      postingUnresolved ||
      posting
    )
      return;
    if (!hasWizardDraftInput(snapshot()) && !coordinatorRef.current) return;
    timerRef.current = setTimeout(() => {
      void flush().catch(() => undefined);
    }, 400);
    return () => {
      if (timerRef.current) clearTimeout(timerRef.current);
    };
  }, [snapshotKey, canWriteDrafts, posting, postingUnresolved]);

  // Active request lifetime is independent of attachment status renders.
  useEffect(() => {
    for (const item of receipt.attachments) {
      if (
        item.serverId &&
        !item.previewUrl &&
        isImageAttachment(item) &&
        item.previewStatus !== "error"
      )
        void loadPreview(item.id);
    }
  });

  return {
    draftId,
    saving,
    failed,
    conflict,
    posting,
    postingUnresolved,
    loading: latestDraftQuery.isPending,
    loadFailed: latestDraftQuery.isError,
    flush,
    post,
    reload,
    discardDraft,
    loadAttachmentFile,
    retryPreview: loadPreview,
    hasInput: () => dirtyRef.current || hasWizardDraftInput(snapshot()),
  };
}
