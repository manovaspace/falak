import {
  remainingAttachmentSlots,
  validateAttachmentCaption,
} from "../../../lib/entry-rules";
import type { MessageKey } from "../../../lib/i18n";
import {
  type AttachmentDefaults,
  createObjectPreviewUrl,
  effectiveAttachmentCaption,
  type WizardAttachment,
} from "../model/expense-attachments";
import { ACCEPTED_TYPES, expenseFileError } from "../model/expense-wizard";

/** Return an updated attachment list after processing one file, or an error key. */
export function applyProcessedFile(
  items: readonly WizardAttachment[],
  itemId: string,
  processed: File,
): { items: WizardAttachment[]; error?: MessageKey } {
  const fileError = expenseFileError(processed);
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

/** Validate and build pending attachment placeholders for newly selected files. */
export function preparePendingAttachments(
  incoming: FileList | readonly File[],
  existingCount: number,
): { pending: WizardAttachment[]; error?: MessageKey } {
  const pending: WizardAttachment[] = [];
  let slots = remainingAttachmentSlots(existingCount);
  let error: MessageKey | undefined;
  for (const file of Array.from(incoming)) {
    if (!ACCEPTED_TYPES.includes(file.type)) {
      error ??= "expenseFileType";
      continue;
    }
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
