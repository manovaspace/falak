import { apiErrorCode, OpsApiError } from "@falak/core";
import type { Attachment } from "@falak/core/api/generated";
import type { MessageKey } from "../../../lib/i18n";
import { isTransportError, networkErrorKey } from "../../../shared/errors";

export type AttachmentKind = "receipt" | "other";

export type AttachmentKindMeta = {
  kind: AttachmentKind;
  labelKey: MessageKey;
  descriptionKey: MessageKey;
};

/** Single registry for attachment kinds, labels, and descriptions. */
export const ATTACHMENT_KIND_REGISTRY: readonly AttachmentKindMeta[] = [
  {
    kind: "receipt",
    labelKey: "attachmentKindReceipt",
    descriptionKey: "attachmentKindReceiptDesc",
  },
  {
    kind: "other",
    labelKey: "attachmentKindOther",
    descriptionKey: "attachmentKindOtherDesc",
  },
] as const;

export function attachmentKindLabelKey(kind: AttachmentKind): MessageKey {
  return (
    ATTACHMENT_KIND_REGISTRY.find((entry) => entry.kind === kind)?.labelKey ??
    "attachmentKindReceipt"
  );
}

export type WizardAttachmentStatus =
  | "processing"
  | "ready"
  | "uploading"
  | "saved"
  | "error";

export type WizardAttachment = {
  id: string;
  file?: File;
  serverId?: string;
  name: string;
  size: number;
  mimeType: string;
  previewUrl?: string;
  kindOverride?: AttachmentKind;
  captionOverride?: string;
  status: WizardAttachmentStatus;
  /** Display errors use catalog keys. Never render an exception message. */
  error?: MessageKey;
  errorRetryable?: boolean;
  /** Only content or metadata changes increment this revision. */
  localRevision?: number;
  acknowledgedRevision?: number;
  previewStatus?: "idle" | "loading" | "ready" | "error";
};

export type AttachmentSnapshot = Pick<
  WizardAttachment,
  | "id"
  | "serverId"
  | "name"
  | "size"
  | "mimeType"
  | "kindOverride"
  | "captionOverride"
>;

export type AttachmentRemoval = {
  id: string;
  serverId?: string;
  /** An upload may still commit after the user removes the card. */
  uploadPending: boolean;
};

export type AttachmentFileLoader = (item: WizardAttachment) => Promise<Blob>;

export function attachmentSnapshot(item: WizardAttachment): AttachmentSnapshot {
  return {
    id: item.id,
    ...(item.serverId ? { serverId: item.serverId } : {}),
    name: item.name,
    size: item.size,
    mimeType: item.mimeType,
    ...(item.kindOverride !== undefined
      ? { kindOverride: item.kindOverride }
      : {}),
    ...(item.captionOverride !== undefined
      ? { captionOverride: item.captionOverride }
      : {}),
  };
}

export type AttachmentDefaults = {
  kind: AttachmentKind;
  caption: string;
};

export function effectiveAttachmentKind(
  item: Pick<WizardAttachment, "kindOverride">,
  defaults: AttachmentDefaults,
): AttachmentKind {
  return item.kindOverride ?? defaults.kind;
}

export function effectiveAttachmentCaption(
  item: Pick<WizardAttachment, "captionOverride">,
  defaults: AttachmentDefaults,
): string {
  return item.captionOverride ?? defaults.caption;
}

export function hasAttachmentOverrides(
  item: Pick<WizardAttachment, "kindOverride" | "captionOverride">,
): boolean {
  return item.kindOverride !== undefined || item.captionOverride !== undefined;
}

export function isImageAttachment(
  item: Pick<WizardAttachment, "mimeType" | "name">,
): boolean {
  if (item.mimeType.startsWith("image/")) return true;
  return /\.(png|jpe?g|webp|gif)$/i.test(item.name);
}

export function isPdfAttachment(
  item: Pick<WizardAttachment, "mimeType" | "name">,
): boolean {
  if (item.mimeType === "application/pdf") return true;
  return /\.pdf$/i.test(item.name);
}

export function createObjectPreviewUrl(file: File): string | undefined {
  if (
    !file.type.startsWith("image/") ||
    typeof URL === "undefined" ||
    typeof URL.createObjectURL !== "function"
  ) {
    return undefined;
  }
  return URL.createObjectURL(file);
}

export function revokeObjectPreviewUrl(url?: string): void {
  if (
    url?.startsWith("blob:") &&
    typeof URL !== "undefined" &&
    typeof URL.revokeObjectURL === "function"
  ) {
    URL.revokeObjectURL(url);
  }
}

export function classifyAttachmentUploadError(
  error: unknown,
  online = typeof navigator === "undefined" ? true : navigator.onLine,
): { key: MessageKey; retryable: boolean } {
  if (isTransportError(error)) {
    return { key: networkErrorKey(online), retryable: true };
  }
  if (error instanceof OpsApiError) {
    const code = apiErrorCode(error);
    if (error.status === 413 || code === "file_too_large") {
      return { key: "transactionFileTooLarge", retryable: false };
    }
    if (
      error.status === 415 ||
      code === "unsupported_file_type" ||
      code === "invalid_file_type" ||
      code === "unsupported_media_type"
    ) {
      return { key: "transactionFileType", retryable: false };
    }
    if (code === "plan_limit_reached") {
      return { key: "planLimitReached", retryable: false };
    }
    if (code === "expense_voided") {
      return { key: "entryVoidedError", retryable: false };
    }
    if (code === "expense_core_field_hidden") {
      return { key: "entryCoreFieldHidden", retryable: false };
    }
    if ([400, 403, 404, 409, 422].includes(error.status)) {
      return { key: "attachmentUploadRejected", retryable: false };
    }
  }
  return { key: "attachmentUploadFailed", retryable: true };
}

export function attachmentFromServer(att: Attachment): WizardAttachment {
  return {
    id: `server-${att.id}`,
    serverId: att.id,
    name: att.original_filename,
    size: att.size_bytes,
    mimeType: att.media_type,
    kindOverride: att.kind,
    captionOverride: att.caption ?? "",
    status: "saved",
  };
}
