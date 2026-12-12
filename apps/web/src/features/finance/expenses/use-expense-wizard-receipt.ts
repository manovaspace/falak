import { useRef, useState } from "react";
import {
  MAX_ENTRY_ATTACHMENTS,
  remainingAttachmentSlots,
} from "../../../lib/entry-rules";
import { useI18n } from "../../../lib/i18n";
import { ACCEPTED_TYPES, expenseFileError } from "../model/expense-wizard";
import { compressReceiptFile } from "../model/image-compression";
import type { PendingEntryAttachment } from "./EntryWizardSections";

/** Receipt image: pick, drop, compress, remove and validation, plus extra attachments. */
export function useExpenseWizardReceipt({
  markDirty,
}: {
  markDirty: () => void;
}) {
  const { t } = useI18n();
  const fileInputRef = useRef<HTMLInputElement>(null);
  const cameraInputRef = useRef<HTMLInputElement>(null);

  // Image data
  const [imageData, setImageData] = useState<string>("");
  const [_originalFilename, setOriginalFilename] = useState<string>("");
  const [fileSize, setFileSize] = useState<number>(0);
  const [hasServerFile, setHasServerFile] = useState<boolean>(false);
  const [primaryAttachmentKind, setPrimaryAttachmentKind] = useState<
    "receipt" | "other"
  >("receipt");
  const [primaryAttachmentCaption, setPrimaryAttachmentCaption] =
    useState<string>("");
  const [extraAttachments, setExtraAttachments] = useState<
    PendingEntryAttachment[]
  >([]);
  const [file, setFile] = useState<File | null>(null);
  const pickedFileRef = useRef<File | null>(null);
  const pendingFileRef = useRef<File | null>(null);
  const pendingRemoveFileRef = useRef(false);

  const [isDragging, setIsDragging] = useState(false);
  const [showFullPreview, setShowFullPreview] = useState(false);
  const [errorMessage, setErrorMessage] = useState<string | null>(null);

  const setPrimaryFile = (processed: File) => {
    markDirty();
    setFile(processed);
    pickedFileRef.current = processed;
    pendingFileRef.current = processed;
    pendingRemoveFileRef.current = false;
    setHasServerFile(false);
    setOriginalFilename(processed.name);
    setFileSize(processed.size);

    const reader = new FileReader();
    reader.onload = (e) => {
      const result = e.target?.result;
      if (typeof result === "string") {
        setImageData(result);
      }
    };
    reader.readAsDataURL(processed);
  };

  const handleFilesProcess = async (incoming: FileList | readonly File[]) => {
    const list = Array.from(incoming);
    if (list.length === 0) return;

    setErrorMessage(null);
    let firstError: string | null = null;
    let hasPrimary = Boolean(
      file || pickedFileRef.current || imageData || hasServerFile,
    );
    let slotsLeft = remainingAttachmentSlots(
      (hasPrimary ? 1 : 0) + extraAttachments.length,
    );
    const addedExtras: PendingEntryAttachment[] = [];

    for (const raw of list) {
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

      if (!hasPrimary) {
        setPrimaryFile(processed);
        hasPrimary = true;
        slotsLeft = Math.max(0, slotsLeft - 1);
        continue;
      }

      if (slotsLeft <= 0) {
        firstError ??= t("attachmentsLimit").replace(
          "{max}",
          String(MAX_ENTRY_ATTACHMENTS),
        );
        break;
      }
      slotsLeft -= 1;
      addedExtras.push({
        id: `${Date.now()}-${Math.random().toString(36).slice(2, 8)}`,
        file: processed,
        kind: "receipt",
        caption: "",
      });
    }

    if (addedExtras.length > 0) {
      markDirty();
      setExtraAttachments((prev) => [...prev, ...addedExtras]);
    }
    if (firstError) {
      setErrorMessage(firstError);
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

  const removeImage = () => {
    markDirty();
    setImageData("");
    setFile(null);
    pickedFileRef.current = null;
    setHasServerFile(false);
    setOriginalFilename("");
    setFileSize(0);
    pendingFileRef.current = null;
    pendingRemoveFileRef.current = true;
  };

  return {
    fileInputRef,
    cameraInputRef,
    imageData,
    _originalFilename,
    setOriginalFilename,
    fileSize,
    setFileSize,
    hasServerFile,
    setHasServerFile,
    primaryAttachmentKind,
    setPrimaryAttachmentKind,
    primaryAttachmentCaption,
    setPrimaryAttachmentCaption,
    extraAttachments,
    setExtraAttachments,
    file,
    setFile,
    pickedFileRef,
    pendingFileRef,
    pendingRemoveFileRef,
    isDragging,
    setIsDragging,
    showFullPreview,
    setShowFullPreview,
    errorMessage,
    handleFileProcess,
    handleFilesProcess,
    handleDrop,
    removeImage,
  };
}

export type ExpenseWizardReceipt = ReturnType<typeof useExpenseWizardReceipt>;
