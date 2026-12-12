import { useEffect, useRef, useState } from "react";
import {
  MAX_ENTRY_ATTACHMENTS,
  remainingAttachmentSlots,
  validateAttachmentCaption,
} from "../../../lib/entry-rules";
import { useI18n } from "../../../lib/i18n";
import {
  type AttachmentDefaults,
  type AttachmentKind,
  createObjectPreviewUrl,
  effectiveAttachmentCaption,
  effectiveAttachmentKind,
  revokeObjectPreviewUrl,
  type WizardAttachment,
  type WizardAttachmentStatus,
} from "../model/expense-attachments";
import { ACCEPTED_TYPES, expenseFileError } from "../model/expense-wizard";
import { compressReceiptFile } from "../model/image-compression";

/** Unified attachment state: pick, drop, compress, defaults/overrides, preview, and removal. */
export function useExpenseWizardReceipt({
  markDirty,
}: {
  markDirty: () => void;
}) {
  const { t } = useI18n();
  const fileInputRef = useRef<HTMLInputElement>(null);
  const cameraInputRef = useRef<HTMLInputElement>(null);

  const [attachments, setAttachments] = useState<WizardAttachment[]>([]);
  const attachmentsRef = useRef<WizardAttachment[]>([]);
  attachmentsRef.current = attachments;

  const [defaults, setDefaults] = useState<AttachmentDefaults>({
    kind: "receipt",
    caption: "",
  });

  const removedServerIdsRef = useRef<string[]>([]);
  const processingLockRef = useRef(false);
  const [processingCount, setProcessingCount] = useState(0);

  const [isDragging, setIsDragging] = useState(false);
  const [previewAttachmentId, setPreviewAttachmentId] = useState<string | null>(
    null,
  );
  const [errorMessage, setErrorMessage] = useState<string | null>(null);

  // Revoke all local object URLs on unmount.
  useEffect(() => {
    return () => {
      for (const item of attachmentsRef.current) {
        revokeObjectPreviewUrl(item.previewUrl);
      }
    };
  }, []);

  const previewAttachment = previewAttachmentId
    ? (attachments.find((item) => item.id === previewAttachmentId) ?? null)
    : null;
  const showFullPreview = previewAttachment !== null;

  const openPreview = (attachmentId?: string) => {
    const targetId = attachmentId ?? attachments[0]?.id ?? null;
    setPreviewAttachmentId(targetId);
  };

  const setShowFullPreview = (open: boolean) => {
    if (!open) {
      setPreviewAttachmentId(null);
    } else if (!previewAttachmentId && attachments[0]) {
      setPreviewAttachmentId(attachments[0].id);
    }
  };

  const updateDefaultKind = (next: AttachmentKind) => {
    markDirty();
    setDefaults((prev) => ({ ...prev, kind: next }));
  };

  const updateDefaultCaption = (next: string) => {
    markDirty();
    setDefaults((prev) => ({ ...prev, caption: next }));
  };

  const setAttachmentKindOverride = (id: string, next: AttachmentKind) => {
    markDirty();
    setAttachments((prev) =>
      prev.map((item) =>
        item.id === id ? { ...item, kindOverride: next } : item,
      ),
    );
  };

  const setAttachmentCaptionOverride = (id: string, next: string) => {
    markDirty();
    setAttachments((prev) =>
      prev.map((item) =>
        item.id === id ? { ...item, captionOverride: next } : item,
      ),
    );
  };

  const resetAttachmentOverrides = (id: string) => {
    markDirty();
    setAttachments((prev) =>
      prev.map((item) =>
        item.id === id
          ? {
              ...item,
              kindOverride: undefined,
              captionOverride: undefined,
            }
          : item,
      ),
    );
  };

  const updateAttachmentStatus = (
    id: string,
    status: WizardAttachmentStatus,
    error?: string,
  ) => {
    setAttachments((prev) =>
      prev.map((item) => (item.id === id ? { ...item, status, error } : item)),
    );
  };

  const setAttachmentServerId = (id: string, serverId: string) => {
    setAttachments((prev) =>
      prev.map((item) =>
        item.id === id
          ? { ...item, serverId, status: "saved", error: undefined }
          : item,
      ),
    );
  };

  const setAttachmentPreviewUrl = (id: string, previewUrl: string) => {
    setAttachments((prev) =>
      prev.map((item) => {
        if (item.id !== id) return item;
        if (item.previewUrl && item.previewUrl !== previewUrl) {
          revokeObjectPreviewUrl(item.previewUrl);
        }
        return { ...item, previewUrl };
      }),
    );
  };

  const handleFilesProcess = async (incoming: FileList | readonly File[]) => {
    const list = Array.from(incoming);
    if (list.length === 0 || processingLockRef.current) return;

    processingLockRef.current = true;
    setProcessingCount(list.length);
    setErrorMessage(null);
    let firstError: string | null = null;
    let slotsLeft = remainingAttachmentSlots(attachmentsRef.current.length);
    const added: WizardAttachment[] = [];

    try {
      for (const raw of list) {
        if (slotsLeft <= 0) {
          firstError ??= t("attachmentsLimit").replace(
            "{max}",
            String(MAX_ENTRY_ATTACHMENTS),
          );
          break;
        }
        if (!ACCEPTED_TYPES.includes(raw.type)) {
          firstError ??= t("expenseFileType");
          continue;
        }
        const processed = await compressReceiptFile(raw);
        const fileErr = expenseFileError(processed);
        if (fileErr) {
          firstError ??= t(fileErr);
          continue;
        }
        slotsLeft -= 1;
        const previewUrl = createObjectPreviewUrl(processed);
        added.push({
          id: `${Date.now()}-${Math.random().toString(36).slice(2, 8)}`,
          file: processed,
          name: processed.name,
          size: processed.size,
          mimeType: processed.type,
          previewUrl,
          status: "ready",
        });
      }

      if (added.length > 0) {
        markDirty();
        setAttachments((prev) => [...prev, ...added]);
      }
      if (firstError) {
        setErrorMessage(firstError);
      }
    } finally {
      processingLockRef.current = false;
      setProcessingCount(0);
    }
  };

  const handleFileProcess = (picked: File) => {
    void handleFilesProcess([picked]);
  };

  const handleDrop = (e: React.DragEvent) => {
    e.preventDefault();
    setIsDragging(false);
    if (e.dataTransfer.files?.length) {
      void handleFilesProcess(e.dataTransfer.files);
    }
  };

  const removeAttachment = (id: string) => {
    markDirty();
    const target = attachmentsRef.current.find((item) => item.id === id);
    if (target) {
      revokeObjectPreviewUrl(target.previewUrl);
      if (target.serverId) {
        removedServerIdsRef.current.push(target.serverId);
      }
    }
    if (previewAttachmentId === id) {
      setPreviewAttachmentId(null);
    }
    setAttachments((prev) => prev.filter((item) => item.id !== id));
  };

  const hydrateFromServer = (items: WizardAttachment[]) => {
    for (const old of attachmentsRef.current) {
      revokeObjectPreviewUrl(old.previewUrl);
    }
    removedServerIdsRef.current = [];
    setAttachments(items);
  };

  const defaultCaptionError = validateAttachmentCaption(defaults.caption);
  const itemCaptionErrors = new Map<
    string,
    ReturnType<typeof validateAttachmentCaption>
  >();
  for (const item of attachments) {
    const err = validateAttachmentCaption(
      effectiveAttachmentCaption(item, defaults),
    );
    if (err) {
      itemCaptionErrors.set(item.id, err);
    }
  }
  const hasCaptionErrors =
    Boolean(defaultCaptionError) || itemCaptionErrors.size > 0;

  return {
    fileInputRef,
    cameraInputRef,
    attachments,
    attachmentsRef,
    defaults,
    updateDefaultKind,
    updateDefaultCaption,
    setAttachmentKindOverride,
    setAttachmentCaptionOverride,
    resetAttachmentOverrides,
    updateAttachmentStatus,
    setAttachmentServerId,
    setAttachmentPreviewUrl,
    hydrateFromServer,
    removedServerIdsRef,
    processingCount,
    isDragging,
    setIsDragging,
    showFullPreview,
    setShowFullPreview,
    previewAttachment,
    previewAttachmentId,
    openPreview,
    errorMessage,
    defaultCaptionError,
    itemCaptionErrors,
    hasCaptionErrors,
    handleFileProcess,
    handleFilesProcess,
    handleDrop,
    removeAttachment,
    resolveKind: (item: WizardAttachment) =>
      effectiveAttachmentKind(item, defaults),
    resolveCaption: (item: WizardAttachment) =>
      effectiveAttachmentCaption(item, defaults),
  };
}

export type ExpenseWizardReceipt = ReturnType<typeof useExpenseWizardReceipt>;
