import { useCallback, useEffect, useRef, useState } from "react";
import { MAX_ENTRY_ATTACHMENTS } from "../../../lib/entry-rules";
import { useI18n } from "../../../lib/i18n";
import { compressReceiptFile } from "../model/image-compression";
import {
  type AttachmentDefaults,
  type AttachmentKind,
  type AttachmentRemoval,
  attachmentSnapshot,
  effectiveAttachmentCaption,
  effectiveAttachmentKind,
  revokeObjectPreviewUrl,
  type WizardAttachment,
  type WizardAttachmentStatus,
} from "../model/transaction-attachments";
import {
  applyAttachmentServerAck,
  applyAttachmentStatus,
  applyProcessedFile,
  clearAttachmentErrorItem,
  collectAttachmentCaptionErrors,
  markInheritedDefaultsChanged,
  preparePendingAttachments,
} from "./wizard-receipt-helpers";

/** Owns attachment edits, processing, acknowledgements, and preview resources. */
export function useTransactionWizardReceipt({
  markDirty,
  processFile = compressReceiptFile,
}: {
  markDirty: () => void;
  processFile?: (file: File) => Promise<File>;
}) {
  const { t, localizeDigits } = useI18n();
  const fileInputRef = useRef<HTMLInputElement>(null);
  const cameraInputRef = useRef<HTMLInputElement>(null);
  const [attachments, setAttachments] = useState<WizardAttachment[]>([]);
  const attachmentsRef = useRef<WizardAttachment[]>([]);
  const [defaults, setDefaults] = useState<AttachmentDefaults>({
    kind: "receipt",
    caption: "",
  });
  const defaultsRef = useRef(defaults);
  const [editRevision, setEditRevision] = useState(0);
  const editRevisionRef = useRef(0);
  const removedServerIdsRef = useRef<string[]>([]);
  const removedAttachmentIdsRef = useRef(new Set<string>());
  const removalsRef = useRef(new Map<string, AttachmentRemoval>());
  const processingChainRef = useRef<Promise<void>>(Promise.resolve());
  const generationRef = useRef(0);
  const mountedRef = useRef(true);
  const markDirtyRef = useRef(markDirty);
  markDirtyRef.current = markDirty;
  const [isDragging, setIsDragging] = useState(false);
  const [previewAttachmentId, setPreviewAttachmentId] = useState<string | null>(
    null,
  );
  const [errorMessage, setErrorMessage] = useState<string | null>(null);

  const recordEdit = useCallback(() => {
    markDirtyRef.current();
    editRevisionRef.current += 1;
    setEditRevision(editRevisionRef.current);
  }, []);

  const commit = useCallback(
    (items: WizardAttachment[], edited = false) => {
      attachmentsRef.current = items;
      if (mountedRef.current) setAttachments(items);
      if (edited && mountedRef.current) recordEdit();
    },
    [recordEdit],
  );

  const cancelProcessing = useCallback(() => {
    generationRef.current += 1;
    const pending = attachmentsRef.current.filter(
      (item) => item.status === "processing",
    );
    for (const item of pending) revokeObjectPreviewUrl(item.previewUrl);
    commit(
      attachmentsRef.current.filter((item) => item.status !== "processing"),
    );
  }, [commit]);

  useEffect(() => {
    mountedRef.current = true;
    return () => {
      mountedRef.current = false;
      generationRef.current += 1;
      for (const item of attachmentsRef.current)
        revokeObjectPreviewUrl(item.previewUrl);
    };
  }, []);

  const editItem = useCallback(
    (id: string, patch: Partial<WizardAttachment>) => {
      if (!attachmentsRef.current.some((item) => item.id === id)) return;
      commit(
        attachmentsRef.current.map((item) =>
          item.id === id
            ? {
                ...item,
                ...patch,
                localRevision: (item.localRevision ?? 0) + 1,
                status: item.status === "processing" ? "processing" : "ready",
              }
            : item,
        ),
        true,
      );
    },
    [commit],
  );

  const updateDefaults = useCallback(
    (patch: Partial<AttachmentDefaults>) => {
      const next = { ...defaultsRef.current, ...patch };
      if (
        next.kind === defaultsRef.current.kind &&
        next.caption === defaultsRef.current.caption
      )
        return;
      const changed = markInheritedDefaultsChanged(
        attachmentsRef.current,
        patch,
      );
      defaultsRef.current = next;
      setDefaults(next);
      commit(changed, true);
    },
    [commit],
  );

  const updateAttachmentStatus = useCallback(
    (id: string, status: WizardAttachmentStatus, error?: unknown) => {
      commit(applyAttachmentStatus(attachmentsRef.current, id, status, error));
    },
    [commit],
  );

  const clearAttachmentError = useCallback(
    (id: string) => {
      const next = clearAttachmentErrorItem(attachmentsRef.current, id);
      if (next) commit(next);
    },
    [commit],
  );

  const setAttachmentServerId = useCallback(
    (id: string, serverId: string, acknowledgedRevision?: number) => {
      if (removedAttachmentIdsRef.current.has(id)) {
        removalsRef.current.set(id, { id, serverId, uploadPending: false });
        if (!removedServerIdsRef.current.includes(serverId))
          removedServerIdsRef.current.push(serverId);
        return;
      }
      commit(
        applyAttachmentServerAck(
          attachmentsRef.current,
          id,
          serverId,
          acknowledgedRevision,
        ),
      );
    },
    [commit],
  );

  const setAttachmentPreviewUrl = useCallback(
    (id: string, previewUrl: string) => {
      const target = attachmentsRef.current.find((item) => item.id === id);
      if (!mountedRef.current || !target) {
        revokeObjectPreviewUrl(previewUrl);
        return;
      }
      if (target.previewUrl !== previewUrl)
        revokeObjectPreviewUrl(target.previewUrl);
      commit(
        attachmentsRef.current.map((item) =>
          item.id === id
            ? {
                ...item,
                previewUrl,
                previewStatus: "ready",
              }
            : item,
        ),
      );
    },
    [commit],
  );

  const setAttachmentPreviewStatus = useCallback(
    (id: string, previewStatus: WizardAttachment["previewStatus"]) => {
      commit(
        attachmentsRef.current.map((item) =>
          item.id === id ? { ...item, previewStatus } : item,
        ),
      );
    },
    [commit],
  );

  const handleFilesProcess = (
    incoming: FileList | readonly File[],
  ): Promise<void> => {
    if (!mountedRef.current) return Promise.resolve();
    const generation = generationRef.current;
    const { pending, error } = preparePendingAttachments(
      incoming,
      attachmentsRef.current.length,
    );
    if (error)
      setErrorMessage(
        t(error).replace(
          "{max}",
          localizeDigits(String(MAX_ENTRY_ATTACHMENTS)),
        ),
      );
    else setErrorMessage(null);
    if (pending.length === 0) return processingChainRef.current;
    commit([...attachmentsRef.current, ...pending], true);
    const run = processingChainRef.current.then(async () => {
      for (const item of pending) {
        if (generation !== generationRef.current || !mountedRef.current) return;
        if (!attachmentsRef.current.some((current) => current.id === item.id))
          continue;
        try {
          const processed = await processFile(item.file!);
          if (generation !== generationRef.current || !mountedRef.current)
            return;
          if (!attachmentsRef.current.some((current) => current.id === item.id))
            continue;
          const result = applyProcessedFile(
            attachmentsRef.current,
            item.id,
            processed,
          );
          if (result.error) setErrorMessage(t(result.error));
          commit(result.items, true);
        } catch {
          if (generation !== generationRef.current || !mountedRef.current)
            return;
          setErrorMessage(t("attachmentProcessingFailed"));
          commit(
            attachmentsRef.current.filter((current) => current.id !== item.id),
            true,
          );
        }
      }
    });
    processingChainRef.current = run.catch(() => undefined);
    return run;
  };

  const removeAttachment = useCallback(
    (id: string) => {
      const target = attachmentsRef.current.find((item) => item.id === id);
      if (!target) return;
      removedAttachmentIdsRef.current.add(id);
      removalsRef.current.set(id, {
        id,
        serverId: target.serverId,
        uploadPending: target.status === "uploading",
      });
      if (
        target.serverId &&
        !removedServerIdsRef.current.includes(target.serverId)
      )
        removedServerIdsRef.current.push(target.serverId);
      revokeObjectPreviewUrl(target.previewUrl);
      setPreviewAttachmentId((current) => (current === id ? null : current));
      commit(
        attachmentsRef.current.filter((item) => item.id !== id),
        true,
      );
    },
    [commit],
  );

  const acknowledgeRemoval = useCallback((id: string) => {
    const removal = removalsRef.current.get(id);
    if (removal?.uploadPending) return;
    removalsRef.current.delete(id);
    if (removal?.serverId)
      removedServerIdsRef.current = removedServerIdsRef.current.filter(
        (value) => value !== removal.serverId,
      );
    // Keep the ID tombstone until hydration. Late upload responses must not revive it.
  }, []);

  const hydrateFromServer = useCallback(
    (
      items: WizardAttachment[],
      nextDefaults: AttachmentDefaults = { kind: "receipt", caption: "" },
    ) => {
      generationRef.current += 1;
      for (const old of attachmentsRef.current) {
        if (!items.some((item) => item.previewUrl === old.previewUrl))
          revokeObjectPreviewUrl(old.previewUrl);
      }
      removedServerIdsRef.current = [];
      removedAttachmentIdsRef.current.clear();
      removalsRef.current.clear();
      defaultsRef.current = { ...nextDefaults };
      setDefaults(defaultsRef.current);
      setPreviewAttachmentId(null);
      commit(
        items.map((item) => ({
          ...item,
          localRevision: item.localRevision ?? 0,
        })),
      );
    },
    [commit],
  );

  const openPreview = (id?: string) => {
    const target = id ?? attachmentsRef.current[0]?.id;
    if (target && attachmentsRef.current.some((item) => item.id === target))
      setPreviewAttachmentId(target);
  };
  const previewAttachment =
    attachments.find((item) => item.id === previewAttachmentId) ?? null;
  const { defaultCaptionError, itemCaptionErrors } =
    collectAttachmentCaptionErrors(attachments, defaults);

  return {
    fileInputRef,
    cameraInputRef,
    attachments,
    attachmentsRef,
    defaults,
    defaultsRef,
    editRevision,
    editRevisionRef,
    removedServerIdsRef,
    removedAttachmentIdsRef,
    removalsRef,
    updateDefaultKind: (kind: AttachmentKind) => updateDefaults({ kind }),
    updateDefaultCaption: (caption: string) => updateDefaults({ caption }),
    setAttachmentKindOverride: (id: string, kindOverride: AttachmentKind) =>
      editItem(id, { kindOverride }),
    setAttachmentCaptionOverride: (id: string, captionOverride: string) =>
      editItem(id, { captionOverride }),
    resetAttachmentOverrides: (id: string) =>
      editItem(id, { kindOverride: undefined, captionOverride: undefined }),
    updateAttachmentStatus,
    clearAttachmentError,
    setAttachmentServerId,
    setAttachmentPreviewUrl,
    setAttachmentPreviewStatus,
    hydrateFromServer,
    acknowledgeRemoval,
    removeAttachment,
    processingCount: attachments.filter((item) => item.status === "processing")
      .length,
    waitForProcessing: () => processingChainRef.current,
    cancelProcessing,
    isDragging,
    setIsDragging,
    showFullPreview: previewAttachment !== null,
    setShowFullPreview: (open: boolean) =>
      open ? openPreview() : setPreviewAttachmentId(null),
    previewAttachment,
    previewAttachmentId,
    openPreview,
    errorMessage,
    defaultCaptionError,
    itemCaptionErrors,
    hasCaptionErrors:
      Boolean(defaultCaptionError) || itemCaptionErrors.size > 0,
    handleFileProcess: (file: File) => void handleFilesProcess([file]),
    handleFilesProcess,
    handleDrop: (event: React.DragEvent) => {
      event.preventDefault();
      setIsDragging(false);
      if (event.dataTransfer.files?.length)
        void handleFilesProcess(event.dataTransfer.files);
    },
    getSnapshot: () => ({
      defaults: { ...defaultsRef.current },
      items: attachmentsRef.current.map(attachmentSnapshot),
    }),
    getSerializableSnapshot: () => ({
      defaults: { ...defaultsRef.current },
      attachments: attachmentsRef.current.map(attachmentSnapshot),
    }),
    resolveKind: (item: WizardAttachment) =>
      effectiveAttachmentKind(item, defaultsRef.current),
    resolveCaption: (item: WizardAttachment) =>
      effectiveAttachmentCaption(item, defaultsRef.current),
  };
}

export type TransactionWizardReceipt = ReturnType<
  typeof useTransactionWizardReceipt
>;
