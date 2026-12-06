import { useRef, useState } from "react";
import { useI18n } from "../../../lib/i18n";
import { expenseFileError } from "../model/expense-wizard";
import type { PendingEntryAttachment } from "./EntryWizardSections";

/** Receipt image: pick, drop, remove and validation, plus the extra attachments. */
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

  const handleFileProcess = (file: File) => {
    setErrorMessage(null);
    const fileError = expenseFileError(file);
    if (fileError) {
      setErrorMessage(t(fileError));
      return;
    }

    markDirty();
    setFile(file);
    pickedFileRef.current = file;
    pendingFileRef.current = file;
    pendingRemoveFileRef.current = false;
    setHasServerFile(false);
    setOriginalFilename(file.name);
    setFileSize(file.size);

    const reader = new FileReader();
    reader.onload = (e) => {
      const result = e.target?.result;
      if (typeof result === "string") {
        setImageData(result);
      }
    };
    reader.readAsDataURL(file);
  };

  const handleDrop = (e: React.DragEvent) => {
    e.preventDefault();
    setIsDragging(false);
    if (e.dataTransfer.files?.[0]) {
      handleFileProcess(e.dataTransfer.files[0]);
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
    handleDrop,
    removeImage,
  };
}

export type ExpenseWizardReceipt = ReturnType<typeof useExpenseWizardReceipt>;
