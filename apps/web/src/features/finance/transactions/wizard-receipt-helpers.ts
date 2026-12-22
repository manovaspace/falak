import {
  remainingAttachmentSlots,
  validateAttachmentCaption,
} from "../../../lib/entry-rules";
import type { MessageKey } from "../../../lib/i18n";
import {
  type AttachmentDefaults,
  classifyAttachmentUploadError,
  createObjectPreviewUrl,
  effectiveAttachmentCaption,
  type WizardAttachment,
  type WizardAttachmentStatus,
} from "../model/transaction-attachments";
import {
  ACCEPTED_TYPES,
  transactionFileError,
} from "../model/transaction-wizard";

/** Return an updated attachment list after processing one file, or an error key. */
export function applyProcessedFile(
  items: readonly WizardAttachment[],
  itemId: string,
  processed: File,
): { items: WizardAttachment[]; error?: MessageKey } {
  const fileError = transactionFileError(processed);
  if (fileError) {
    return {
      items: items.filter((current) => current.id !== itemId),
      error: fileError,
    };
  }
  const previewUrl = createObjectPreviewUrl(processed);
  return {
    items: items.map((current) =>
      current.id === itemId
        ? {
            ...current,
            file: processed,
            name: processed.name,
            size: processed.size,
            mimeType: processed.type,
            previewUrl,
            previewStatus: previewUrl ? "ready" : "idle",
            status: "ready",
          }
        : current,
    ),
  };
}

function resolveMimeType(file: File): string {
  if (file.type) return file.type;
  const ext = file.name.split(".").pop()?.toLowerCase();
  if (ext === "jpg" || ext === "jpeg") return "image/jpeg";
  if (ext === "png") return "image/png";
  if (ext === "pdf") return "application/pdf";
  return "";
}

/** Validate and build pending attachment placeholders for newly selected files. */
export function preparePendingAttachments(
  incoming: FileList | readonly File[],
  existingCount: number,
): { pending: WizardAttachment[]; error?: MessageKey } {
  const pending: WizardAttachment[] = [];
  let slots = remainingAttachmentSlots(existingCount);
  let error: MessageKey | undefined;
  for (const rawFile of Array.from(incoming)) {
    const mimeType = resolveMimeType(rawFile);
    if (!ACCEPTED_TYPES.includes(mimeType)) {
      error ??= "transactionFileType";
      continue;
    }
    const file =
      rawFile.type === mimeType
        ? rawFile
        : new File([rawFile], rawFile.name, {
            type: mimeType,
            lastModified: rawFile.lastModified,
          });
    if (slots === 0) {
      error ??= "attachmentsLimit";
      break;
    }
    slots -= 1;
    pending.push({
      id: crypto.randomUUID(),
      file,
      name: file.name,
      size: file.size,
      mimeType: file.type,
      status: "processing",
      localRevision: 0,
    });
  }
  return { pending, error };
}

/** Mark attachments inheriting changed default fields so they re-sync. */
export function markInheritedDefaultsChanged(
  items: readonly WizardAttachment[],
  patch: Partial<AttachmentDefaults>,
): WizardAttachment[] {
  return items.map((item) => {
    const affected =
      (patch.kind !== undefined && item.kindOverride === undefined) ||
      (patch.caption !== undefined && item.captionOverride === undefined);
    return affected
      ? {
          ...item,
          localRevision: (item.localRevision ?? 0) + 1,
          status:
            item.status === "processing"
              ? ("processing" as const)
              : ("ready" as const),
        }
      : item;
  });
}

/** Update an attachment's server ID and acknowledged revision after upload/patch. */
export function applyAttachmentServerAck(
  items: readonly WizardAttachment[],
  id: string,
  serverId: string,
  acknowledgedRevision?: number,
): WizardAttachment[] {
  return items.map((item) => {
    if (item.id !== id) return item;
    const revision = acknowledgedRevision ?? item.localRevision ?? 0;
    return {
      ...item,
      serverId,
      acknowledgedRevision: revision,
      status: revision === (item.localRevision ?? 0) ? "saved" : "ready",
      error: undefined,
    };
  });
}

/** Compute caption validation errors for default and per-attachment overrides. */
export function collectAttachmentCaptionErrors(
  attachments: readonly WizardAttachment[],
  defaults: AttachmentDefaults,
) {
  const defaultCaptionError = validateAttachmentCaption(defaults.caption);
  const itemCaptionErrors = new Map<string, MessageKey>();
  for (const item of attachments) {
    const error = validateAttachmentCaption(
      effectiveAttachmentCaption(item, defaults),
    );
    if (error) itemCaptionErrors.set(item.id, error);
  }
  return { defaultCaptionError, itemCaptionErrors };
}

/** Apply an upload/sync status update (with classified error) to one attachment. */
export function applyAttachmentStatus(
  items: readonly WizardAttachment[],
  id: string,
  status: WizardAttachmentStatus,
  error?: unknown,
): WizardAttachment[] {
  const classified =
    status === "error" ? classifyAttachmentUploadError(error) : null;
  return items.map((item) =>
    item.id === id
      ? {
          ...item,
          status,
          error: classified?.key,
          errorRetryable: classified?.retryable,
        }
      : item,
  );
}

/** Reset an errored attachment back to ready so a manual retry can re-upload it. */
export function clearAttachmentErrorItem(
  items: readonly WizardAttachment[],
  id: string,
): WizardAttachment[] | null {
  if (items.find((item) => item.id === id)?.status !== "error") return null;
  return items.map((item) =>
    item.id === id && item.status === "error"
      ? {
          ...item,
          status: "ready",
          error: undefined,
          errorRetryable: undefined,
        }
      : item,
  );
}
