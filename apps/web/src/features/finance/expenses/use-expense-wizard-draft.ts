import {
  type Dispatch,
  type MutableRefObject,
  type SetStateAction,
  useEffect,
  useRef,
  useState,
} from "react";
import {
  draftFromApi,
  draftToJsonInput,
  type ExpenseWizardDraft,
  isEmptyExpenseDraft,
} from "../../../lib/expense-draft";
import { opsApi } from "../../../shared/api";
import type {
  useDraftAttachmentActions,
  useExpenseDraftActions,
  useLatestExpenseDraft,
} from "../api/attachments";
import {
  type AttachmentKind,
  attachmentFromServer,
  effectiveAttachmentCaption,
  effectiveAttachmentKind,
  isImageAttachment,
  type WizardAttachment,
} from "../model/expense-attachments";
import type { ExpenseWizardFields } from "./use-expense-wizard-fields";
import type { ExpenseWizardReceipt } from "./use-expense-wizard-receipt";

const DRAFT_WRITE_DELAY_MS = 400;
const LEGACY_SERVER_ID = "__legacy__";

/** Server draft: hydrate the latest one, autosave edits + multi-file attachments, and discard on close. */
export function useExpenseWizardDraft({
  canWriteDrafts,
  latestDraftQuery,
  draftActions,
  draftAttachmentActions,
  step,
  setStep,
  dirtyRef,
  fields,
  receipt,
}: {
  canWriteDrafts: boolean;
  latestDraftQuery: ReturnType<typeof useLatestExpenseDraft>;
  draftActions: ReturnType<typeof useExpenseDraftActions>;
  draftAttachmentActions: ReturnType<typeof useDraftAttachmentActions>;
  step: 0 | 1 | 2;
  setStep: Dispatch<SetStateAction<0 | 1 | 2>>;
  dirtyRef: MutableRefObject<boolean>;
  fields: ExpenseWizardFields;
  receipt: ExpenseWizardReceipt;
}) {
  const {
    amount,
    categoryId,
    title,
    purchaseAt,
    accountId,
    providerId,
    siteId,
    paidAmount,
    paidAll,
    paymentMethod,
    paidAt,
    dueOn,
    referenceNo,
    notes,
  } = fields.values;
  const {
    attachments,
    attachmentsRef,
    defaults,
    hydrateFromServer,
    removedServerIdsRef,
    setAttachmentServerId,
    setAttachmentPreviewUrl,
    updateAttachmentStatus,
  } = receipt;

  const [draftId, setDraftId] = useState<string | null>(null);
  const draftIdRef = useRef<string | null>(null);
  const hydratedRef = useRef(false);
  const fetchedServerIdsRef = useRef<Set<string>>(new Set());
  const syncedMetaRef = useRef<
    Map<string, { kind: AttachmentKind; caption: string }>
  >(new Map());

  const hasAttachments = attachments.length > 0;
  const defaultsRef = useRef(defaults);
  defaultsRef.current = defaults;

  // One snapshot covers every field persisted to the server draft.
  const draftSnapshot: ExpenseWizardDraft = {
    step,
    amount,
    categoryId,
    title,
    purchaseAt,
    paidAmount,
    paidAll,
    paymentMethod,
    paidAt,
    accountId,
    providerId,
    siteId,
    dueOn,
    referenceNo,
    notes,
    hasFile: hasAttachments,
    fileName: attachments[0]?.name || undefined,
    fileSize: attachments[0]?.size || undefined,
  };
  const draftRef = useRef(draftSnapshot);
  draftRef.current = draftSnapshot;
  const finishedRef = useRef(false);
  const saveChainRef = useRef<Promise<void>>(Promise.resolve());

  async function syncAttachmentsToDraft(activeDraftId: string) {
    const removed = removedServerIdsRef.current.splice(0);
    for (const serverId of removed) {
      try {
        if (serverId === LEGACY_SERVER_ID) {
          await draftActions.updateDraft(
            activeDraftId,
            draftToJsonInput(draftRef.current, { removeFile: true }),
          );
        } else {
          await draftAttachmentActions.deleteAttachment(
            activeDraftId,
            serverId,
          );
        }
        syncedMetaRef.current.delete(serverId);
      } catch {
        removedServerIdsRef.current.push(serverId);
      }
    }

    const currentItems = attachmentsRef.current;
    const currentDefaults = defaultsRef.current;
    for (let idx = 0; idx < currentItems.length; idx += 1) {
      const item = currentItems[idx];
      if (!item) continue;
      const kind = effectiveAttachmentKind(item, currentDefaults);
      const caption = effectiveAttachmentCaption(item, currentDefaults).trim();

      if (!item.serverId && item.file) {
        updateAttachmentStatus(item.id, "uploading");
        try {
          const created = await draftAttachmentActions.addAttachment(
            activeDraftId,
            {
              file: item.file,
              kind,
              ...(caption ? { caption } : {}),
              position: idx,
            },
          );
          syncedMetaRef.current.set(created.id, { kind, caption });
          setAttachmentServerId(item.id, created.id);
        } catch {
          updateAttachmentStatus(item.id, "ready");
        }
      } else if (item.serverId && item.serverId !== LEGACY_SERVER_ID) {
        const last = syncedMetaRef.current.get(item.serverId);
        if (!last || last.kind !== kind || last.caption !== caption) {
          try {
            await draftAttachmentActions.updateAttachment(
              activeDraftId,
              item.serverId,
              { kind, caption: caption || null },
            );
            syncedMetaRef.current.set(item.serverId, { kind, caption });
          } catch {
            // Keep dirty in syncedMetaRef so next save retries metadata sync.
          }
        }
      }
    }
  }

  function enqueueSave(snapshot: ExpenseWizardDraft): Promise<void> {
    if (!canWriteDrafts || finishedRef.current) return Promise.resolve();
    const run = saveChainRef.current.then(async () => {
      if (finishedRef.current) return;
      try {
        const body = draftToJsonInput(snapshot);
        if (!draftIdRef.current) {
          if (isEmptyExpenseDraft(snapshot)) return;
          const created = await draftActions.createDraft(body);
          draftIdRef.current = created.id;
          setDraftId(created.id);
        } else {
          await draftActions.updateDraft(draftIdRef.current, body);
        }
        if (draftIdRef.current) {
          await syncAttachmentsToDraft(draftIdRef.current);
        }
      } catch {
        // Autosave errors are non-blocking; next edit or submit retries.
      }
    });
    saveChainRef.current = run.catch(() => undefined);
    return run;
  }

  async function discardDraft() {
    finishedRef.current = true;
    await saveChainRef.current;
    const id = draftIdRef.current;
    draftIdRef.current = null;
    setDraftId(null);
    if (id && canWriteDrafts) {
      try {
        await draftActions.deleteDraft(id);
      } catch {
        // Closing the wizard should not be blocked if cleanup fails.
      }
    }
  }

  // Hydrate the author's latest server draft when the wizard opens.
  // biome-ignore lint/correctness/useExhaustiveDependencies: the setters come from the fields and receipt hooks and are stable state setters.
  useEffect(() => {
    if (hydratedRef.current || dirtyRef.current) return;
    if (latestDraftQuery.isPending) return;
    hydratedRef.current = true;
    const serverDraft = latestDraftQuery.data;
    if (!serverDraft) return;
    const mapped = draftFromApi(serverDraft);
    draftIdRef.current = serverDraft.id;
    setDraftId(serverDraft.id);
    setStep(mapped.step);
    const current = fields.form.getValues();
    fields.form.reset({
      ...current,
      amount: mapped.amount,
      categoryId: mapped.categoryId || current.categoryId,
      title: mapped.title,
      purchaseAt: mapped.purchaseAt || current.purchaseAt,
      accountId: mapped.accountId,
      providerId: mapped.providerId,
      siteId: mapped.siteId,
      paidAmount: mapped.paidAmount,
      paidAll: mapped.paidAll,
      paymentMethod: mapped.paymentMethod ?? current.paymentMethod,
      paidAt: mapped.paidAt || mapped.purchaseAt || current.paidAt,
      dueOn: mapped.dueOn,
      referenceNo: mapped.referenceNo ?? "",
      notes: mapped.notes,
    });

    const hydratedItems: WizardAttachment[] = [];
    if (serverDraft.attachments && serverDraft.attachments.length > 0) {
      for (const att of serverDraft.attachments) {
        const item = attachmentFromServer(att);
        hydratedItems.push(item);
        syncedMetaRef.current.set(att.id, {
          kind: att.kind,
          caption: (att.caption ?? "").trim(),
        });
      }
    } else if (mapped.hasFile && serverDraft.original_filename) {
      hydratedItems.push({
        id: `server-${LEGACY_SERVER_ID}`,
        serverId: LEGACY_SERVER_ID,
        name: serverDraft.original_filename,
        size: serverDraft.file_size ?? 0,
        mimeType: serverDraft.media_type ?? "application/octet-stream",
        kindOverride: "receipt",
        captionOverride: "",
        status: "saved",
      });
    }
    if (hydratedItems.length > 0) {
      hydrateFromServer(hydratedItems);
    }
  }, [latestDraftQuery.isPending, latestDraftQuery.data]);

  // Fetch authenticated preview object URLs for hydrated server image attachments.
  // biome-ignore lint/correctness/useExhaustiveDependencies: setAttachmentPreviewUrl is stable.
  useEffect(() => {
    if (!draftId) return;
    let cancelled = false;
    for (const item of attachments) {
      if (
        !item.serverId ||
        item.previewUrl ||
        !isImageAttachment(item) ||
        fetchedServerIdsRef.current.has(item.serverId)
      ) {
        continue;
      }
      fetchedServerIdsRef.current.add(item.serverId);
      const promise =
        item.serverId === LEGACY_SERVER_ID
          ? draftActions.downloadFile(draftId)
          : opsApi.downloadExpenseDraftAttachmentFile(draftId, item.serverId);
      void promise
        .then((blob) => {
          if (
            cancelled ||
            typeof URL === "undefined" ||
            typeof URL.createObjectURL !== "function"
          ) {
            return;
          }
          const url = URL.createObjectURL(blob);
          setAttachmentPreviewUrl(item.id, url);
        })
        .catch(() => {
          fetchedServerIdsRef.current.delete(item.serverId ?? "");
        });
    }
    return () => {
      cancelled = true;
    };
  }, [draftId, attachments]);

  // Save after a pause in editing so the draft survives across reloads and devices.
  // biome-ignore lint/correctness/useExhaustiveDependencies: every field reschedules the debounced server save.
  useEffect(() => {
    if (!dirtyRef.current || finishedRef.current) return;
    if (!draftIdRef.current && isEmptyExpenseDraft(draftRef.current)) return;
    const timer = setTimeout(() => {
      void enqueueSave(draftRef.current);
    }, DRAFT_WRITE_DELAY_MS);
    return () => clearTimeout(timer);
  }, [
    canWriteDrafts,
    step,
    amount,
    categoryId,
    title,
    purchaseAt,
    paidAmount,
    paidAll,
    paymentMethod,
    paidAt,
    accountId,
    providerId,
    siteId,
    dueOn,
    referenceNo,
    notes,
    attachments,
    defaults,
  ]);

  return {
    draftId,
    setDraftId,
    draftIdRef,
    draftRef,
    finishedRef,
    saveChainRef,
    hasAttachments,
    discardDraft,
  };
}
