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
  draftToMultipartInput,
  type ExpenseWizardDraft,
  isEmptyExpenseDraft,
} from "../../../lib/expense-draft";
import type {
  useExpenseDraftActions,
  useLatestExpenseDraft,
} from "../api/attachments";
import { useExpenseDraftFile } from "../api/attachments";
import type { ExpenseWizardFields } from "./use-expense-wizard-fields";
import type { ExpenseWizardReceipt } from "./use-expense-wizard-receipt";

const DRAFT_WRITE_DELAY_MS = 400;

/** Server draft: hydrate the latest one, autosave edits, and discard on close. */
export function useExpenseWizardDraft({
  canWriteDrafts,
  latestDraftQuery,
  draftActions,
  step,
  setStep,
  dirtyRef,
  fields,
  receipt,
}: {
  canWriteDrafts: boolean;
  latestDraftQuery: ReturnType<typeof useLatestExpenseDraft>;
  draftActions: ReturnType<typeof useExpenseDraftActions>;
  step: 0 | 1;
  setStep: Dispatch<SetStateAction<0 | 1>>;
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
    imageData,
    _originalFilename,
    setOriginalFilename,
    fileSize,
    setFileSize,
    hasServerFile,
    setHasServerFile,
    file,
    setFile,
    pendingFileRef,
    pendingRemoveFileRef,
  } = receipt;

  const [draftId, setDraftId] = useState<string | null>(null);
  const draftIdRef = useRef<string | null>(null);
  const hydratedRef = useRef(false);

  const serverFileUrl = useExpenseDraftFile(
    draftId,
    hasServerFile && !file && !imageData,
  );
  const previewUrl = imageData || (hasServerFile ? (serverFileUrl ?? "") : "");
  const hasImage = Boolean(previewUrl || hasServerFile);

  // One snapshot covers every field persisted to the server draft.
  const draftSnapshot: ExpenseWizardDraft = {
    step: step === 1 ? 1 : 0,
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
    hasFile: hasImage,
    fileName: _originalFilename || undefined,
    fileSize: fileSize || undefined,
  };
  const draftRef = useRef(draftSnapshot);
  draftRef.current = draftSnapshot;
  const finishedRef = useRef(false);
  const saveChainRef = useRef<Promise<void>>(Promise.resolve());

  function enqueueSave(snapshot: ExpenseWizardDraft): Promise<void> {
    if (!canWriteDrafts || finishedRef.current) return Promise.resolve();
    const run = saveChainRef.current.then(async () => {
      if (finishedRef.current) return;
      const fileToUpload = pendingFileRef.current;
      const removeFile = pendingRemoveFileRef.current;
      pendingFileRef.current = null;
      pendingRemoveFileRef.current = false;
      try {
        const body = fileToUpload
          ? draftToMultipartInput(snapshot, fileToUpload)
          : draftToJsonInput(snapshot, { removeFile });
        if (!draftIdRef.current) {
          if (isEmptyExpenseDraft(snapshot)) return;
          const created = await draftActions.createDraft(body);
          draftIdRef.current = created.id;
          setDraftId(created.id);
          if (fileToUpload) {
            setHasServerFile(true);
            setFile(null);
          }
        } else {
          await draftActions.updateDraft(draftIdRef.current, body);
          if (fileToUpload) {
            setHasServerFile(true);
            setFile(null);
          }
        }
      } catch {
        if (fileToUpload) pendingFileRef.current = fileToUpload;
        if (removeFile) pendingRemoveFileRef.current = true;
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
    if (mapped.hasFile) {
      setHasServerFile(true);
      setOriginalFilename(mapped.fileName ?? "");
      setFileSize(mapped.fileSize ?? 0);
    }
  }, [latestDraftQuery.isPending, latestDraftQuery.data]);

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
    hasImage,
    file,
    fileSize,
  ]);

  return {
    draftId,
    setDraftId,
    draftIdRef,
    draftRef,
    finishedRef,
    saveChainRef,
    previewUrl,
    hasImage,
    discardDraft,
  };
}
