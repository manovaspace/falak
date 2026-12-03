"use client";

import {
  AmountInput,
  Button,
  Checkbox,
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  Field,
  Input,
  ProgressiveDialog,
} from "@manovaspace/ui";
import {
  PickerTrigger,
  Textarea,
  WheelDateTimePicker,
} from "@manovaspace/ui/experimental";
import { type FormEvent, useEffect, useRef, useState } from "react";
import { usePermissions } from "../../lib/auth";
import {
  type ExpenseCategory,
  useExpenseCategories,
} from "../../lib/data/expense-categories";
import {
  buildCreateEntryBody,
  useCreateEntry,
  useCreateTransfer,
  useEntryAttachmentActions,
  useExpenseDraftActions,
  useExpenseDraftFile,
  useLatestExpenseDraft,
} from "../../lib/data/expenses";
import { useSiteOptions } from "../../lib/data/iam";
import {
  useCreateMoneyAccount,
  useMoneyAccounts,
} from "../../lib/data/money-accounts";
import { usePartyOptions } from "../../lib/data/parties";
import {
  type Provider,
  useCreateProvider,
  useProviders,
} from "../../lib/data/providers";
import {
  allowedCreateEntryTypes,
  type CreateEntryKind,
  entryCoreFieldErrors,
  entryFieldVisibility,
  validateTransferInput,
} from "../../lib/entry-rules";
import {
  draftFromApi,
  draftToJsonInput,
  draftToMultipartInput,
  draftToPostInput,
  type ExpenseWizardDraft,
  isEmptyExpenseDraft,
} from "../../lib/expense-draft";
import {
  normalizePurchaseInstant,
  shiftCalendarDay,
  shiftInstantToTehranDay,
  tehranCalendarDay,
} from "../../lib/expense-edit";
import { formatFileSize } from "../../lib/file-size";
import { useI18n } from "../../lib/i18n";
import type { ExpenseDraft } from "../../lib/store";
import { useDebouncedValue } from "../../lib/use-debounced-value";
import { useDialog } from "../Dialog";
import {
  ExpenseSiteField,
  visibleExpenseSites,
} from "../expenses/ExpenseSiteField";
import Icon, { type IconName } from "../Icon";
import { OptionalWheelDatePicker } from "../OptionalWheelDatePicker";
import { type EntityPickerOption, EntityPickerSheet } from "./EntityPicker";
import {
  EntryExtraAttachmentsPanel,
  EntryTypeSelector,
  EntryWizardCoreFields,
  EntryWizardExtraPickers,
  type PendingEntryAttachment,
} from "./EntryWizardSections";
import {
  FinanceAccountForm,
  PartyFormFooter,
  ProviderForm,
} from "./ExpensePartyForms";
import { StepSection, SuccessContent } from "./StepContent";
import { useSubmitState } from "./WizardComponents";

const MAX_FILE_BYTES = 10 * 1024 * 1024; // 10 MiB
// The API accepts JPEG, PNG and PDF only.
const ACCEPTED_TYPES = ["image/jpeg", "image/png", "application/pdf"];

/** Whole Toman from the digits PriceInput keeps; 0 when empty. */
function digitsToNumber(value: string): number {
  return Number.parseInt(value.replace(/\D/g, ""), 10) || 0;
}

const categoryIcons: Record<string, IconName> = {
  ingredients: "box",
  produce: "arrowIn",
  packaging: "box",
  equipment: "settings",
  utilities: "chart",
  other: "more",
};

export type ExpenseWizardProps = {
  onSubmit: (draft: ExpenseDraft) => Promise<void>;
  onClose: () => void;
  /** The active organization; server drafts require an active organization. */
  orgId: string | null;
  /** The signed-in account; kept for wizard caller parity. */
  userId: string;
};

const DRAFT_WRITE_DELAY_MS = 400;
/** Pause before a typed picker search is sent to the server. */
const PICKER_SEARCH_DELAY_MS = 250;

export function ExpenseWizard({
  onSubmit,
  onClose,
  orgId,
}: ExpenseWizardProps) {
  const { locale, t, localizeDigits } = useI18n();
  const dialog = useDialog();
  const permissions = usePermissions();
  const allowedEntryTypes = allowedCreateEntryTypes(permissions);
  const defaultEntryType: CreateEntryKind = allowedEntryTypes[0] ?? "out";
  const fileInputRef = useRef<HTMLInputElement>(null);
  const cameraInputRef = useRef<HTMLInputElement>(null);
  const canWriteDrafts =
    Boolean(orgId) &&
    (permissions.has("finance.entries.write") ||
      permissions.has("finance.entries.write.own"));
  const latestDraftQuery = useLatestExpenseDraft(canWriteDrafts);
  const draftActions = useExpenseDraftActions();
  const createEntry = useCreateEntry();
  const createTransfer = useCreateTransfer();
  const attachmentActions = useEntryAttachmentActions();

  const [entryType, setEntryType] = useState<CreateEntryKind>(defaultEntryType);
  const [draftId, setDraftId] = useState<string | null>(null);
  const draftIdRef = useRef<string | null>(null);
  const dirtyRef = useRef(false);
  const hydratedRef = useRef(false);

  // Step 0: Expense Image, Step 1: Fields (transfers start directly at Step 1)
  const [step, setStep] = useState<0 | 1>(
    defaultEntryType === "transfer" ? 1 : 0,
  );
  const [complete, setComplete] = useState(false);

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

  // Field data
  const categoriesQuery = useExpenseCategories();
  const categories = categoriesQuery.data ?? [];
  const [amount, setAmount] = useState<string>("");
  const [categoryId, setCategoryId] = useState<string>(categories[0]?.id || "");

  useEffect(() => {
    const firstCategory = categories[0];
    if (!categoryId && firstCategory) {
      setCategoryId(firstCategory.id);
    }
  }, [categoryId, categories]);
  const [title, setTitle] = useState<string>("");
  const [purchaseAt, setPurchaseAt] = useState<string>(() =>
    new Date().toISOString(),
  );
  const [accountId, setAccountId] = useState<string>("");
  const [toMoneyAccountId, setToMoneyAccountId] = useState<string>("");
  const [providerId, setProviderId] = useState<string>("");
  const [personPartyId, setPersonPartyId] = useState<string>("");
  const [periodFrom, setPeriodFrom] = useState<string>("");
  const [periodTo, setPeriodTo] = useState<string>("");
  const [siteId, setSiteId] = useState<string>("");
  const [paidAmount, setPaidAmount] = useState<string>("");
  const [paidAll, setPaidAll] = useState<boolean>(false);
  const [dueOn, setDueOn] = useState<string>("");
  const [file, setFile] = useState<File | null>(null);
  const pickedFileRef = useRef<File | null>(null);
  const pendingFileRef = useRef<File | null>(null);
  const pendingRemoveFileRef = useRef(false);
  const submitState = useSubmitState();
  const [notes, setNotes] = useState<string>("");

  const serverFileUrl = useExpenseDraftFile(
    draftId,
    hasServerFile && !file && !imageData,
  );
  const previewUrl = imageData || (hasServerFile ? (serverFileUrl ?? "") : "");
  const hasImage = Boolean(previewUrl || hasServerFile);

  const [isDragging, setIsDragging] = useState(false);
  const [showFullPreview, setShowFullPreview] = useState(false);
  const [isCategoryPageOpen, setIsCategoryPageOpen] = useState(false);
  const [categoryQuery, setCategoryQuery] = useState("");
  const [isAccountPageOpen, setIsAccountPageOpen] = useState(false);
  const [accountQuery, setAccountQuery] = useState("");
  const [isToAccountPageOpen, setIsToAccountPageOpen] = useState(false);
  const [toAccountQuery, setToAccountQuery] = useState("");
  const [isAddingAccount, setIsAddingAccount] = useState(false);
  const [accountCanSave, setAccountCanSave] = useState(false);
  const [isProviderPageOpen, setIsProviderPageOpen] = useState(false);
  const [providerQuery, setProviderQuery] = useState("");
  const [isPersonPageOpen, setIsPersonPageOpen] = useState(false);
  const [personQuery, setPersonQuery] = useState("");
  const [isAddingProvider, setIsAddingProvider] = useState(false);
  const [providerCanSave, setProviderCanSave] = useState(false);
  const [errorMessage, setErrorMessage] = useState<string | null>(null);

  // While "paid in full" is checked the paid amount is the total, so it
  // follows every edit to the total. Editing Paid clears the box.
  const parsedAmount = digitsToNumber(amount);
  const paidDigits = paidAll ? amount : paidAmount;
  const parsedPaid = digitsToNumber(paidDigits);
  const paidExceedsTotal = parsedPaid > parsedAmount;
  const showDueDate = parsedAmount > 0 && parsedPaid < parsedAmount;
  const todayTehranDay = tehranCalendarDay();
  const yesterdayTehranDay = shiftCalendarDay(todayTehranDay, -1);
  const purchaseTehranDay = tehranCalendarDay(purchaseAt);

  // One snapshot covers every field persisted to the server draft.
  const draftSnapshot: ExpenseWizardDraft = {
    step: step === 1 ? 1 : 0,
    amount,
    categoryId,
    title,
    purchaseAt,
    paidAmount,
    paidAll,
    accountId,
    providerId,
    siteId,
    dueOn,
    notes,
    hasFile: hasImage,
    fileName: _originalFilename || undefined,
    fileSize: fileSize || undefined,
  };
  const draftRef = useRef(draftSnapshot);
  draftRef.current = draftSnapshot;
  const finishedRef = useRef(false);
  const saveChainRef = useRef<Promise<void>>(Promise.resolve());

  function markDirty() {
    dirtyRef.current = true;
  }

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
    setAmount(mapped.amount);
    if (mapped.categoryId) setCategoryId(mapped.categoryId);
    setTitle(mapped.title);
    if (mapped.purchaseAt) setPurchaseAt(mapped.purchaseAt);
    setAccountId(mapped.accountId);
    setProviderId(mapped.providerId);
    setSiteId(mapped.siteId);
    setPaidAmount(mapped.paidAmount);
    setPaidAll(mapped.paidAll);
    setDueOn(mapped.dueOn);
    setNotes(mapped.notes);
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
    accountId,
    providerId,
    siteId,
    dueOn,
    notes,
    hasImage,
    file,
    fileSize,
  ]);

  // Active M1 money accounts, counterparties (providers + parties), and people.
  const canReadParties = permissions.has("parties.read");
  const accountAll = useMoneyAccounts({ includeInactive: false });
  const providerAll = useProviders();
  const partiesQuery = usePartyOptions({
    includeInactive: false,
    enabled: canReadParties,
  });
  const sitesQuery = useSiteOptions();
  const providerSearch = useDebouncedValue(
    providerQuery,
    PICKER_SEARCH_DELAY_MS,
  ).trim();
  const providerSearched = useProviders({
    q: providerSearch,
    enabled: providerSearch !== "",
  });
  const providerList = providerSearch ? providerSearched : providerAll;
  const createMoneyAccount = useCreateMoneyAccount();
  const createProvider = useCreateProvider();

  const selectedCategory =
    categories.find((cat) => cat.id === categoryId) || categories[0];
  const selectedAccount = (accountAll.data ?? []).find(
    (account) => account.id === accountId,
  );
  const selectedToAccount = (accountAll.data ?? []).find(
    (account) => account.id === toMoneyAccountId,
  );
  const selectedProvider =
    providerAll.data?.find((provider) => provider.id === providerId) ??
    (() => {
      const party = partiesQuery.parties.find((p) => p.id === providerId);
      return party ? { id: party.id, name: party.displayName } : undefined;
    })();
  const selectedPerson = partiesQuery.parties.find(
    (party) => party.id === personPartyId,
  );

  const vis = entryFieldVisibility(selectedCategory, entryType);
  const multiSite = visibleExpenseSites(sitesQuery.sites, siteId).length > 1;
  const hasAnyAttachment = hasImage || extraAttachments.length > 0;
  const coreErrors =
    entryType === "transfer"
      ? {}
      : entryCoreFieldErrors(selectedCategory, {
          hasCounterparty: Boolean(providerId),
          hasPerson: Boolean(personPartyId),
          hasSite: Boolean(siteId),
          hasAttachment: hasAnyAttachment,
          periodFrom,
          periodTo,
          multiSite,
        });
  const transferErrors =
    entryType === "transfer"
      ? validateTransferInput({
          fromAccountId: accountId,
          toAccountId: toMoneyAccountId,
          amount: parsedAmount,
          occurredAt: purchaseAt,
        })
      : {};

  const normalizedCategoryQuery = categoryQuery.trim().toLowerCase();
  const filteredCategories = categories.filter((cat) => {
    if (!cat.is_active && cat.id !== categoryId) return false;
    if (!normalizedCategoryQuery) return true;
    const name = locale === "fa" ? cat.name_fa : cat.name_en;
    const otherName = locale === "fa" ? cat.name_en : cat.name_fa;
    return (
      name.toLowerCase().includes(normalizedCategoryQuery) ||
      otherName.toLowerCase().includes(normalizedCategoryQuery)
    );
  });

  const normalizedAccountQuery = accountQuery.trim().toLowerCase();
  const normalizedToAccountQuery = toAccountQuery.trim().toLowerCase();
  const allAccountOptions: EntityPickerOption[] = (accountAll.data ?? []).map(
    (account) => ({
      id: account.id,
      label: account.label,
      description: [account.bankName, account.currency]
        .filter(Boolean)
        .join(" · "),
      icon: "user",
    }),
  );
  const accountOptions = normalizedAccountQuery
    ? allAccountOptions.filter((opt) =>
        `${opt.label} ${opt.description ?? ""}`
          .toLowerCase()
          .includes(normalizedAccountQuery),
      )
    : allAccountOptions;
  const toAccountOptions = normalizedToAccountQuery
    ? allAccountOptions.filter((opt) =>
        `${opt.label} ${opt.description ?? ""}`
          .toLowerCase()
          .includes(normalizedToAccountQuery),
      )
    : allAccountOptions;

  const providerOptions: EntityPickerOption[] = (() => {
    const rows: EntityPickerOption[] = (providerList.data ?? []).map(
      (provider: Provider) => ({
        id: provider.id,
        label: provider.name,
        description: [
          provider.description,
          provider.phone ? localizeDigits(provider.phone) : "",
        ]
          .filter(Boolean)
          .join(" · "),
        icon: "users",
      }),
    );
    const q = providerSearch.toLowerCase();
    for (const party of partiesQuery.parties) {
      if (rows.some((r) => r.id === party.id)) continue;
      if (q && !party.displayName.toLowerCase().includes(q)) continue;
      rows.push({ id: party.id, label: party.displayName, icon: "users" });
    }
    return rows;
  })();

  const normalizedPersonQuery = personQuery.trim().toLowerCase();
  const personOptions: EntityPickerOption[] = partiesQuery.parties
    .filter((party) =>
      normalizedPersonQuery
        ? party.displayName.toLowerCase().includes(normalizedPersonQuery)
        : true,
    )
    .map((party) => ({
      id: party.id,
      label: party.displayName,
      icon: "user",
    }));

  // Each picker is a bottom sheet over the form; closing one resets its add form.
  function closePickers() {
    setIsCategoryPageOpen(false);
    setIsAccountPageOpen(false);
    setIsToAccountPageOpen(false);
    setIsAddingAccount(false);
    setIsProviderPageOpen(false);
    setIsPersonPageOpen(false);
    setIsAddingProvider(false);
  }

  const handleFileProcess = (file: File) => {
    setErrorMessage(null);
    if (file.size > MAX_FILE_BYTES) {
      setErrorMessage(t("expenseFileTooLarge"));
      return;
    }

    if (!ACCEPTED_TYPES.includes(file.type)) {
      setErrorMessage(t("expenseFileType"));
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

  const attemptClose = async () => {
    if (!hasImage && !amount && !title) {
      await discardDraft();
      onClose();
      return;
    }
    const accepted = await dialog.confirm({
      title: t("exitTitle"),
      body: t("exitBody"),
      confirmLabel: t("exit"),
      tone: "danger",
    });
    if (accepted) {
      await discardDraft();
      onClose();
    }
  };

  const canSubmitStep2 =
    entryType === "transfer"
      ? Object.keys(transferErrors).length === 0
      : Boolean(
          parsedAmount > 0 &&
            categoryId &&
            !paidExceedsTotal &&
            (parsedPaid === 0 || accountId) &&
            Object.keys(coreErrors).length === 0,
        );

  const handleSubmit = async (e?: FormEvent) => {
    e?.preventDefault();
    if (!canSubmitStep2) return;

    const purchaseIso =
      normalizePurchaseInstant(purchaseAt) || new Date().toISOString();
    const done = await submitState.run(async () => {
      await saveChainRef.current;
      if (entryType === "transfer") {
        await createTransfer.mutateAsync({
          money_account_id: accountId,
          to_money_account_id: toMoneyAccountId,
          amount: String(parsedAmount),
          occurred_at: purchaseIso,
          ...(title.trim() ? { title: title.trim() } : {}),
          ...(notes.trim() ? { notes: notes.trim() } : {}),
        });
        return;
      }

      const useLegacyDraftPost =
        entryType === "out" &&
        Boolean(
          draftIdRef.current && canWriteDrafts && hasServerFile && !file,
        ) &&
        !personPartyId &&
        !periodFrom &&
        !periodTo &&
        extraAttachments.length === 0;

      if (useLegacyDraftPost && draftIdRef.current) {
        const fileToUpload = pendingFileRef.current;
        const removeFile = pendingRemoveFileRef.current;
        pendingFileRef.current = null;
        pendingRemoveFileRef.current = false;
        if (fileToUpload || removeFile) {
          try {
            await draftActions.updateDraft(
              draftIdRef.current,
              fileToUpload
                ? draftToMultipartInput(draftRef.current, fileToUpload)
                : draftToJsonInput(draftRef.current, { removeFile: true }),
            );
          } catch (err) {
            if (fileToUpload) pendingFileRef.current = fileToUpload;
            if (removeFile) pendingRemoveFileRef.current = true;
            throw err;
          }
        }
        await draftActions.postDraft(
          draftIdRef.current,
          draftToPostInput(draftRef.current),
        );
        return;
      }

      if (orgId) {
        let primaryFile = file ?? pickedFileRef.current;
        if (!primaryFile && hasServerFile && draftIdRef.current) {
          const blob = await draftActions.downloadFile(draftIdRef.current);
          primaryFile = new File([blob], _originalFilename || "attachment", {
            type: blob.type || "application/octet-stream",
          });
        }

        const filesToUpload: Array<{
          file: File;
          kind: "receipt" | "other";
          caption: string;
        }> = [];
        if (primaryFile) {
          filesToUpload.push({
            file: primaryFile,
            kind: primaryAttachmentKind,
            caption: primaryAttachmentCaption.trim(),
          });
        }
        for (const extra of extraAttachments) {
          filesToUpload.push({
            file: extra.file,
            kind: extra.kind,
            caption: extra.caption.trim(),
          });
        }
        const [firstAttachment, ...remainingAttachments] = filesToUpload;

        const created = await createEntry.mutateAsync(
          buildCreateEntryBody({
            type: entryType,
            categoryId,
            amount: String(parsedAmount),
            title,
            occurredAt: purchaseIso,
            ...(vis.period !== "hidden" && periodFrom ? { periodFrom } : {}),
            ...(vis.period !== "hidden" && periodTo ? { periodTo } : {}),
            ...(showDueDate && dueOn ? { dueOn } : {}),
            ...(accountId ? { moneyAccountId: accountId } : {}),
            ...(vis.counterparty !== "hidden" && providerId
              ? { counterpartyPartyId: providerId }
              : {}),
            ...(vis.person !== "hidden" && personPartyId
              ? { personPartyId }
              : {}),
            ...(vis.site !== "hidden" && siteId ? { siteId } : {}),
            notes,
            ...(parsedPaid > 0 && accountId
              ? {
                  payment: {
                    moneyAccountId: accountId,
                    method: "cash",
                    amount: String(parsedPaid),
                    paidAt: purchaseIso,
                  },
                }
              : {}),
            ...(firstAttachment ? { attachment: firstAttachment } : {}),
          }),
        );

        for (let idx = 0; idx < remainingAttachments.length; idx += 1) {
          const item = remainingAttachments[idx];
          if (!item) continue;
          await attachmentActions.addAttachment(created.id, {
            file: item.file,
            kind: item.kind,
            ...(item.caption ? { caption: item.caption } : {}),
            position: idx + 1,
          });
        }

        if (draftIdRef.current && canWriteDrafts) {
          const id = draftIdRef.current;
          draftIdRef.current = null;
          setDraftId(null);
          await draftActions.deleteDraft(id).catch(() => undefined);
        }
        return;
      }

      await onSubmit({
        title: title.trim() || undefined,
        categoryId,
        amount: parsedAmount,
        ...(parsedPaid > 0 ? { paidAmount: parsedPaid } : {}),
        ...(accountId ? { accountId } : {}),
        ...(providerId ? { providerId } : {}),
        ...(siteId ? { siteId } : {}),
        ...(showDueDate && dueOn ? { dueOn } : {}),
        notes: notes.trim() || undefined,
        purchaseAt: purchaseIso,
        file: file ?? undefined,
      });
    });
    if (done) {
      finishedRef.current = true;
      draftIdRef.current = null;
      setDraftId(null);
      setComplete(true);
    }
  };

  const dialogSteps = [
    { id: "image", label: t("stepReceipt") },
    { id: "details", label: t("expenseDetails") },
  ];
  const dialogLabels = {
    close: t("close"),
    back: t("back"),
    steps: t("wizardSteps"),
  };
  const primaryAction =
    step === 0
      ? {
          label: hasImage ? t("continue") : t("continueWithoutImage"),
          onClick: () => {
            markDirty();
            setStep(1);
          },
        }
      : {
          label: t("submit"),
          onClick: () => void handleSubmit(),
          disabled: !canSubmitStep2 || submitState.pending,
          pending: submitState.pending,
        };

  if (complete) {
    return (
      <ProgressiveDialog
        open
        onClose={onClose}
        title={t("expenseAction")}
        steps={dialogSteps}
        // Past the last step: every step renders as done, none as current.
        stepIndex={dialogSteps.length}
        progress="segments"
        primaryAction={{ label: t("returnHome"), onClick: onClose }}
        labels={dialogLabels}
      >
        <SuccessContent
          icon="receipt"
          title={t("saveSuccess")}
          message={t("done")}
        />
      </ProgressiveDialog>
    );
  }

  return (
    <>
      <ProgressiveDialog
        open
        onClose={attemptClose}
        title={t("expenseAction")}
        steps={dialogSteps}
        stepIndex={step}
        progress="segments"
        onBack={
          step === 1 && entryType !== "transfer"
            ? () => {
                markDirty();
                setStep(0);
              }
            : undefined
        }
        primaryAction={primaryAction}
        error={submitState.error}
        errorAction={{
          label: t("retry"),
          onClick: () => void handleSubmit(),
          pending: submitState.pending,
        }}
        labels={dialogLabels}
      >
        {/* PAGE 1: EXPENSE IMAGE */}
        {step === 0 && (
          <StepSection
            title={t("expenseImage")}
            subtitle={hasImage ? undefined : t("expensePhotoOptional")}
          >
            <EntryTypeSelector
              value={entryType}
              allowedTypes={allowedEntryTypes}
              onChange={(next) => {
                setEntryType(next);
                if (next === "transfer") setStep(1);
              }}
            />
            {errorMessage && (
              <div className="p-3 mb-4 rounded-xl bg-destructive/10 border border-destructive/20 text-destructive text-xs font-medium flex items-center gap-2">
                <Icon name="warning" />
                <span>{errorMessage}</span>
              </div>
            )}

            {hasImage ? (
              /* Attached image preview card - Minimal modern */
              <div className="space-y-4">
                <div className="p-4 rounded-2xl border border-border bg-card shadow-xs flex flex-col sm:flex-row items-center gap-4">
                  <button
                    type="button"
                    onClick={() => setShowFullPreview(true)}
                    className="relative w-28 sm:w-32 aspect-3/4 rounded-xl bg-muted/40 border border-border overflow-hidden shrink-0 group shadow-xs cursor-pointer focus-visible:ring-2 focus-visible:ring-ring flex items-center justify-center"
                    title={t("viewFullImage")}
                  >
                    {previewUrl ? (
                      <img
                        src={previewUrl}
                        alt="Expense preview"
                        className="size-full object-contain p-1 group-hover:scale-105 transition-transform duration-200"
                      />
                    ) : (
                      <Icon
                        name="receipt"
                        className="size-8 text-muted-foreground"
                      />
                    )}
                    <div className="absolute inset-0 bg-black/40 opacity-0 group-hover:opacity-100 flex items-center justify-center text-white transition-opacity">
                      <Icon name="search" className="size-5" />
                    </div>
                  </button>

                  <div className="flex-1 min-w-0 text-center sm:text-start space-y-2.5">
                    <div className="flex flex-wrap items-center justify-center sm:justify-start gap-2">
                      <span className="inline-flex items-center rounded-full border border-status-success/20 bg-status-success/10 px-2.5 py-0.5 text-xs font-medium text-success-ink shrink-0 gap-1.5">
                        <span className="size-1.5 rounded-full bg-status-success" />
                        <span>{t("attachedBadge")}</span>
                      </span>
                      <span className="text-xs text-muted-foreground tabular-nums">
                        {formatFileSize(fileSize, locale, localizeDigits, t)}
                      </span>
                    </div>

                    <p className="text-xs text-muted-foreground">
                      {t("expenseAttached")}
                    </p>

                    <div className="flex flex-wrap items-center justify-center sm:justify-start gap-2 pt-1 text-xs">
                      <Button
                        type="button"
                        variant="outline"
                        size="sm"
                        onClick={() => setShowFullPreview(true)}
                      >
                        <Icon name="search" className="size-3.5" />
                        <span>{t("viewFullImage")}</span>
                      </Button>
                      <Button
                        type="button"
                        variant="outline"
                        size="sm"
                        onClick={() => fileInputRef.current?.click()}
                      >
                        <Icon name="plus" className="size-3.5" />
                        <span>{t("changeImage")}</span>
                      </Button>
                      <Button
                        type="button"
                        variant="destructive"
                        size="sm"
                        onClick={() => {
                          markDirty();
                          setImageData("");
                          setFile(null);
                          pickedFileRef.current = null;
                          setHasServerFile(false);
                          setOriginalFilename("");
                          setFileSize(0);
                          pendingFileRef.current = null;
                          pendingRemoveFileRef.current = true;
                        }}
                      >
                        <Icon name="close" className="size-3.5" />
                        <span>{t("removeImage")}</span>
                      </Button>
                    </div>
                  </div>
                </div>

                {/* AI Auto-fill Future Preparation Notice */}
                <div className="p-3.5 rounded-xl border border-border bg-card/60 flex items-center gap-3 text-xs text-muted-foreground">
                  <div className="size-8 rounded-lg bg-primary/10 text-primary flex items-center justify-center shrink-0">
                    <Icon name="info" />
                  </div>
                  <p className="m-0 leading-relaxed">{t("expenseOcrNotice")}</p>
                </div>

                <input
                  ref={fileInputRef}
                  type="file"
                  accept="image/jpeg,image/png,application/pdf"
                  className="hidden"
                  onChange={(e) => {
                    if (e.target.files?.[0]) {
                      handleFileProcess(e.target.files[0]);
                    }
                  }}
                />
                <input
                  ref={cameraInputRef}
                  type="file"
                  accept="image/jpeg,image/png"
                  capture="environment"
                  className="hidden"
                  onChange={(e) => {
                    if (e.target.files?.[0]) {
                      handleFileProcess(e.target.files[0]);
                    }
                  }}
                />
              </div>
            ) : (
              /* Empty dropzone state */
              <div
                onDragOver={(e) => {
                  e.preventDefault();
                  setIsDragging(true);
                }}
                onDragLeave={() => setIsDragging(false)}
                onDrop={handleDrop}
                aria-label={t("uploadExpenseHint")}
                className={[
                  "w-full border-2 border-dashed rounded-2xl p-6 sm:p-10 text-center transition-all flex flex-col items-center justify-center bg-transparent",
                  isDragging
                    ? "border-primary bg-primary/10 scale-99"
                    : "border-border hover:border-primary/60 hover:bg-muted/30",
                ].join(" ")}
              >
                <input
                  ref={fileInputRef}
                  type="file"
                  accept="image/jpeg,image/png,application/pdf"
                  className="hidden"
                  onChange={(e) => {
                    if (e.target.files?.[0]) {
                      handleFileProcess(e.target.files[0]);
                    }
                  }}
                />
                <input
                  ref={cameraInputRef}
                  type="file"
                  accept="image/jpeg,image/png"
                  capture="environment"
                  className="hidden"
                  onChange={(e) => {
                    if (e.target.files?.[0]) {
                      handleFileProcess(e.target.files[0]);
                    }
                  }}
                />
                <div className="size-14 rounded-2xl bg-primary/10 text-primary flex items-center justify-center mb-3 shadow-xs">
                  <Icon name="receipt" className="size-7" />
                </div>
                <h2 className="text-base sm:text-lg font-bold text-foreground m-0">
                  {t("uploadExpenseHint")}
                </h2>
                <p className="text-xs text-muted-foreground mt-1 max-w-sm">
                  {t("uploadFormatHint")}
                </p>
                <div className="mt-4 flex flex-wrap items-center justify-center gap-2.5">
                  <Button
                    type="button"
                    onClick={() => cameraInputRef.current?.click()}
                    className="gap-2"
                  >
                    <Icon name="camera" className="size-3.5" />
                    <span>{t("cameraTake")}</span>
                  </Button>
                  <Button
                    type="button"
                    variant="outline"
                    onClick={() => fileInputRef.current?.click()}
                    className="gap-2"
                  >
                    <Icon name="plus" className="size-3.5" />
                    <span>{t("uploadFile")}</span>
                  </Button>
                </div>
              </div>
            )}
            {vis.attachment === "hidden" ? (
              <p className="mt-3 text-xs text-muted-foreground">
                {t("attachmentsHiddenHint")}
              </p>
            ) : (
              <EntryExtraAttachmentsPanel
                primaryAttachedCount={hasImage ? 1 : 0}
                primaryKind={primaryAttachmentKind}
                primaryCaption={primaryAttachmentCaption}
                onPrimaryKindChange={setPrimaryAttachmentKind}
                onPrimaryCaptionChange={setPrimaryAttachmentCaption}
                items={extraAttachments}
                onAdd={(item) => setExtraAttachments((prev) => [...prev, item])}
                onUpdate={(id, patch) =>
                  setExtraAttachments((prev) =>
                    prev.map((it) => (it.id === id ? { ...it, ...patch } : it)),
                  )
                }
                onRemove={(id) =>
                  setExtraAttachments((prev) =>
                    prev.filter((it) => it.id !== id),
                  )
                }
                requiredHint={
                  vis.attachment === "required"
                    ? t("attachmentRequiredHint")
                    : undefined
                }
              />
            )}
          </StepSection>
        )}

        {/* PAGE 2: FIELDS. Pickers open as sheets over this form. */}
        {step === 1 && (
          <StepSection>
            <EntryTypeSelector
              value={entryType}
              allowedTypes={allowedEntryTypes}
              onChange={(next) => {
                setEntryType(next);
                if (next === "transfer") setStep(1);
              }}
            />
            {/* Top attached expense mini banner - Minimal modern */}
            {hasImage && (
              <div className="p-2.5 px-3 rounded-xl border border-border bg-card/80 flex items-center justify-between gap-3 mb-4 shadow-2xs">
                <div className="flex items-center gap-2.5 min-w-0">
                  <button
                    type="button"
                    onClick={() => setShowFullPreview(true)}
                    className="size-9 rounded-lg bg-muted border border-border overflow-hidden shrink-0 cursor-pointer hover:opacity-85 transition-opacity flex items-center justify-center"
                    title={t("viewFullImage")}
                  >
                    {previewUrl ? (
                      <img
                        src={previewUrl}
                        alt="Thumbnail"
                        className="size-full object-cover"
                      />
                    ) : (
                      <Icon
                        name="receipt"
                        className="size-4 text-muted-foreground"
                      />
                    )}
                  </button>
                  <div className="flex flex-col min-w-0 text-start">
                    <span className="text-xs font-semibold text-foreground">
                      {t("expenseImage")}
                    </span>
                    <span className="text-xs text-muted-foreground tabular-nums">
                      {formatFileSize(fileSize, locale, localizeDigits, t)}
                    </span>
                  </div>
                </div>
                <Button
                  type="button"
                  variant="link"
                  size="sm"
                  onClick={() => setShowFullPreview(true)}
                  className="shrink-0 gap-1"
                >
                  <Icon name="search" className="size-3.5" />
                  <span>{t("viewFullImage")}</span>
                </Button>
              </div>
            )}

            <form
              onSubmit={(e) => {
                e.preventDefault();
                handleSubmit();
              }}
              className="space-y-4"
            >
              {/* Date and category */}
              <div className="grid grid-cols-1 sm:grid-cols-2 gap-3.5">
                <div className="flex flex-col gap-1.5">
                  <div className="flex items-center justify-between">
                    <span className="text-xs font-semibold text-foreground">
                      {t("expenseDate")}
                    </span>
                    <div className="flex items-center gap-1.5 text-xs">
                      <Button
                        type="button"
                        variant="link"
                        size="sm"
                        onClick={() => {
                          markDirty();
                          setPurchaseAt((current) =>
                            shiftInstantToTehranDay(current, todayTehranDay),
                          );
                        }}
                      >
                        <span
                          className={
                            purchaseTehranDay === todayTehranDay
                              ? "font-semibold"
                              : "text-muted-foreground"
                          }
                        >
                          {t("today")}
                        </span>
                      </Button>
                      <span className="text-muted-foreground/40">•</span>
                      <Button
                        type="button"
                        variant="link"
                        size="sm"
                        onClick={() => {
                          markDirty();
                          setPurchaseAt((current) =>
                            shiftInstantToTehranDay(
                              current,
                              yesterdayTehranDay,
                            ),
                          );
                        }}
                      >
                        <span
                          className={
                            purchaseTehranDay === yesterdayTehranDay
                              ? "font-semibold"
                              : "text-muted-foreground"
                          }
                        >
                          {t("yesterday")}
                        </span>
                      </Button>
                    </div>
                  </div>
                  <WheelDateTimePicker
                    placeholder={t("expenseDate")}
                    value={purchaseAt}
                    onValueChange={(next) => {
                      if (next) {
                        markDirty();
                        setPurchaseAt(next);
                      }
                    }}
                    locale={locale}
                    timeZone="Asia/Tehran"
                    size="touch"
                    className="w-full"
                  />
                </div>

                {entryType !== "transfer" && (
                  <Field
                    label={t("expenseCategory")}
                    htmlFor="wizard-expense-category"
                    required
                  >
                    <PickerTrigger
                      id="wizard-expense-category"
                      size="touch"
                      icon={
                        <Icon
                          name={
                            categoryIcons[selectedCategory?.slug || ""] ||
                            "receipt"
                          }
                          className="size-3"
                        />
                      }
                      label={
                        selectedCategory
                          ? locale === "fa"
                            ? selectedCategory.name_fa
                            : selectedCategory.name_en
                          : undefined
                      }
                      placeholder={t("expenseCategory")}
                      changeLabel={t("change")}
                      aria-required="true"
                      onClick={() => {
                        setCategoryQuery("");
                        setIsCategoryPageOpen(true);
                      }}
                    />
                  </Field>
                )}
              </div>

              {/* Title */}
              <Field label={t("expenseTitle")} htmlFor="wizard-expense-title">
                <Input
                  id="wizard-expense-title"
                  size="touch"
                  value={title}
                  onChange={(e) => {
                    markDirty();
                    setTitle(e.target.value);
                  }}
                  placeholder={t("titlePlaceholder")}
                  maxLength={30}
                />
              </Field>

              {/* Total and account (or Transfer from/to accounts) */}
              <div className="grid grid-cols-1 sm:grid-cols-2 gap-3.5">
                <Field
                  label={t("amount")}
                  htmlFor="wizard-expense-amount"
                  required
                >
                  <AmountInput
                    id="wizard-expense-amount"
                    mode="digits"
                    value={amount}
                    onValueChange={(v) => {
                      markDirty();
                      setAmount(v);
                    }}
                    unit={t("toman")}
                    locale={locale === "fa" ? "fa-IR" : "en-US"}
                    words={false}
                    size="touch"
                    placeholder={localizeDigits("0")}
                    aria-required="true"
                  />
                </Field>

                <Field
                  label={
                    entryType === "transfer"
                      ? t("entryFromAccount")
                      : t("expenseAccount")
                  }
                  htmlFor="wizard-expense-account"
                  required={entryType === "transfer" || parsedPaid > 0}
                  error={
                    entryType === "transfer"
                      ? transferErrors.fromAccountId
                        ? t(transferErrors.fromAccountId)
                        : undefined
                      : parsedPaid > 0 && !accountId
                        ? t("expenseAccountRequired")
                        : undefined
                  }
                >
                  <PickerTrigger
                    id="wizard-expense-account"
                    size="touch"
                    icon={<Icon name="user" className="size-3" />}
                    label={selectedAccount?.label}
                    placeholder={t("selectAccount")}
                    changeLabel={t("change")}
                    aria-required={
                      entryType === "transfer" || parsedPaid > 0 || undefined
                    }
                    onClick={() => {
                      setAccountQuery("");
                      setIsAccountPageOpen(true);
                    }}
                  />
                </Field>
              </div>

              {entryType === "transfer" ? (
                <Field
                  label={t("entryToAccount")}
                  htmlFor="wizard-entry-to-account"
                  required
                  error={
                    transferErrors.toAccountId
                      ? t(transferErrors.toAccountId)
                      : undefined
                  }
                >
                  <PickerTrigger
                    id="wizard-entry-to-account"
                    size="touch"
                    icon={<Icon name="user" className="size-3" />}
                    label={selectedToAccount?.label}
                    placeholder={t("selectAccount")}
                    changeLabel={t("change")}
                    aria-required="true"
                    onClick={() => {
                      setToAccountQuery("");
                      setIsToAccountPageOpen(true);
                    }}
                  />
                </Field>
              ) : (
                <>
                  {/* Counterparty and paid amount */}
                  <div className="grid grid-cols-1 sm:grid-cols-2 gap-3.5">
                    {vis.counterparty !== "hidden" && (
                      <Field
                        label={t("provider")}
                        htmlFor="wizard-expense-provider"
                        required={vis.counterparty === "required"}
                        error={
                          coreErrors.counterparty
                            ? t(coreErrors.counterparty)
                            : undefined
                        }
                      >
                        <PickerTrigger
                          id="wizard-expense-provider"
                          size="touch"
                          icon={<Icon name="users" className="size-3" />}
                          label={selectedProvider?.name}
                          placeholder={t("selectProvider")}
                          changeLabel={t("change")}
                          aria-required={
                            vis.counterparty === "required" || undefined
                          }
                          onClick={() => {
                            setProviderQuery("");
                            setIsProviderPageOpen(true);
                          }}
                        />
                      </Field>
                    )}

                    <div className="flex flex-col gap-1.5">
                      <Field
                        label={t("expensePaid")}
                        htmlFor="wizard-expense-paid"
                        error={
                          paidExceedsTotal
                            ? t("expensePaidExceedsTotal")
                            : undefined
                        }
                      >
                        <AmountInput
                          id="wizard-expense-paid"
                          mode="digits"
                          value={paidDigits}
                          onValueChange={(digits) => {
                            markDirty();
                            setPaidAll(false);
                            setPaidAmount(digits);
                          }}
                          unit={t("toman")}
                          locale={locale === "fa" ? "fa-IR" : "en-US"}
                          words={false}
                          size="touch"
                          placeholder={localizeDigits("0")}
                          disabled={paidAll}
                        />
                      </Field>
                      <div className="flex min-h-11 items-center gap-2">
                        <Checkbox
                          id="wizard-expense-paid-all"
                          checked={paidAll}
                          onCheckedChange={(checked) => {
                            markDirty();
                            const next = checked === true;
                            // Unchecking keeps the figure on screen as the typed value.
                            setPaidAmount(next ? amount : paidDigits);
                            setPaidAll(next);
                          }}
                        />
                        <label
                          htmlFor="wizard-expense-paid-all"
                          className="text-xs font-medium text-foreground cursor-pointer"
                        >
                          {t("paidInFull")}
                        </label>
                      </div>
                    </div>
                  </div>

                  {/* Due date only while money is still owed */}
                  {showDueDate && (
                    <Field label={t("expenseDueDate")}>
                      <OptionalWheelDatePicker
                        placeholder={t("expenseDueDate")}
                        value={dueOn}
                        onChange={(v) => {
                          markDirty();
                          setDueOn(v);
                        }}
                      />
                    </Field>
                  )}

                  <EntryWizardCoreFields
                    vis={vis}
                    personLabel={selectedPerson?.displayName}
                    personRequired={
                      vis.person === "required" ||
                      selectedCategory?.nature === "owner"
                    }
                    onOpenPersonPicker={() => {
                      setPersonQuery("");
                      setIsPersonPageOpen(true);
                    }}
                    periodFrom={periodFrom}
                    periodTo={periodTo}
                    onPeriodFromChange={(day) => {
                      markDirty();
                      setPeriodFrom(day);
                    }}
                    onPeriodToChange={(day) => {
                      markDirty();
                      setPeriodTo(day);
                    }}
                    periodError={
                      coreErrors.period ? t(coreErrors.period) : undefined
                    }
                  />

                  {/* Site (shown only for multi-site organizations) */}
                  {vis.site !== "hidden" && (
                    <ExpenseSiteField
                      id="wizard-expense-site"
                      value={siteId}
                      onChange={(next) => {
                        markDirty();
                        setSiteId(next);
                      }}
                    />
                  )}
                </>
              )}

              {/* Notes */}
              <Field label={t("expenseNotes")} htmlFor="wizard-expense-notes">
                <Textarea
                  id="wizard-expense-notes"
                  rows={2}
                  value={notes}
                  onChange={(e) => {
                    markDirty();
                    setNotes(e.target.value);
                  }}
                  placeholder={t("notesPlaceholder")}
                />
              </Field>
            </form>
          </StepSection>
        )}
      </ProgressiveDialog>

      <EntityPickerSheet
        open={isCategoryPageOpen}
        onClose={closePickers}
        title={t("expenseCategory")}
        searchPlaceholder={t("searchCategories")}
        query={categoryQuery}
        onQueryChange={setCategoryQuery}
        options={filteredCategories.map((cat: ExpenseCategory) => ({
          id: cat.id,
          label: locale === "fa" ? cat.name_fa : cat.name_en,
          description: locale === "fa" ? cat.name_en : cat.name_fa,
          icon: categoryIcons[cat.slug] || "receipt",
        }))}
        selectedId={categoryId}
        onSelect={(id) => {
          if (id) {
            markDirty();
            setCategoryId(id);
          }
          closePickers();
        }}
        isLoading={categoriesQuery.isLoading}
        isError={categoriesQuery.isError}
        onRetry={() => void categoriesQuery.refetch()}
      />
      <EntityPickerSheet
        open={isAccountPageOpen}
        onClose={closePickers}
        title={t("expenseAccount")}
        searchPlaceholder={t("searchFinanceAccounts")}
        query={accountQuery}
        onQueryChange={setAccountQuery}
        options={accountOptions}
        isLoading={accountAll.isPending}
        isError={accountAll.isError}
        onRetry={() => void accountAll.refetch()}
        selectedId={accountId || null}
        onSelect={(id) => {
          markDirty();
          setAccountId(id ?? "");
          closePickers();
        }}
        noneOption={
          entryType === "transfer" || parsedPaid > 0
            ? undefined
            : { label: t("noAccount") }
        }
        addLabel={t("addFinanceAccount")}
        onAdd={() => setIsAddingAccount(true)}
        isAdding={isAddingAccount}
        addForm={
          <>
            <FinanceAccountForm
              formId="wizard-account-form"
              idPrefix="wizard-account"
              pending={createMoneyAccount.isPending}
              onCanSaveChange={setAccountCanSave}
              onSubmit={async (input) => {
                const created = await createMoneyAccount.mutateAsync({
                  kind: "bank_card",
                  label: input.holderName,
                  bankName: input.bankName || undefined,
                  cardNumber: input.accountRef || undefined,
                });
                markDirty();
                setAccountId(created.id);
                closePickers();
              }}
            />
            <div className="mt-3 flex items-center gap-2 [&>button]:flex-1">
              <PartyFormFooter
                formId="wizard-account-form"
                submitLabel={t("save")}
                disabled={!accountCanSave || createMoneyAccount.isPending}
                onCancel={() => setIsAddingAccount(false)}
              />
            </div>
          </>
        }
      />
      <EntityPickerSheet
        open={isProviderPageOpen}
        onClose={closePickers}
        title={t("provider")}
        searchPlaceholder={t("searchProviders")}
        query={providerQuery}
        onQueryChange={setProviderQuery}
        options={providerOptions}
        isLoading={providerList.isPending}
        isError={providerList.isError}
        onRetry={() => void providerList.refetch()}
        selectedId={providerId || null}
        onSelect={(id) => {
          markDirty();
          setProviderId(id ?? "");
          closePickers();
        }}
        noneOption={{ label: t("noProvider") }}
        addLabel={t("addProvider")}
        onAdd={() => setIsAddingProvider(true)}
        isAdding={isAddingProvider}
        addForm={
          <>
            <ProviderForm
              formId="wizard-provider-form"
              idPrefix="wizard-provider"
              pending={createProvider.isPending}
              onCanSaveChange={setProviderCanSave}
              onSubmit={async (input) => {
                const created = await createProvider.mutateAsync(input);
                markDirty();
                setProviderId(created.id);
                closePickers();
              }}
            />
            <div className="mt-3 flex items-center gap-2 [&>button]:flex-1">
              <PartyFormFooter
                formId="wizard-provider-form"
                submitLabel={t("save")}
                disabled={!providerCanSave || createProvider.isPending}
                onCancel={() => setIsAddingProvider(false)}
              />
            </div>
          </>
        }
      />
      <EntryWizardExtraPickers
        isToAccountOpen={isToAccountPageOpen}
        onCloseToAccount={closePickers}
        toAccountQuery={toAccountQuery}
        onToAccountQueryChange={setToAccountQuery}
        toAccountOptions={toAccountOptions}
        toAccountLoading={accountAll.isPending}
        toAccountError={accountAll.isError}
        onRetryToAccount={() => void accountAll.refetch()}
        toMoneyAccountId={toMoneyAccountId}
        onSelectToAccount={(id) => {
          markDirty();
          setToMoneyAccountId(id);
        }}
        isPersonOpen={isPersonPageOpen}
        onClosePerson={closePickers}
        personQuery={personQuery}
        onPersonQueryChange={setPersonQuery}
        personOptions={personOptions}
        personLoading={canReadParties ? partiesQuery.isPending : false}
        personError={canReadParties ? partiesQuery.isError : false}
        onRetryPerson={() => void partiesQuery.refetch()}
        personPartyId={personPartyId}
        onSelectPerson={(id) => {
          markDirty();
          setPersonPartyId(id);
        }}
      />

      {/* Full Image Preview Modal Lightbox */}
      <Dialog open={showFullPreview} onOpenChange={setShowFullPreview}>
        <DialogContent className="max-w-3xl w-full">
          <DialogHeader>
            <DialogTitle>{t("expenseImage")}</DialogTitle>
            <DialogDescription className="sr-only">
              {t("expenseImage")}
            </DialogDescription>
          </DialogHeader>
          {previewUrl && (
            <div className="overflow-auto p-2 flex items-center justify-center max-h-[75vh]">
              <img
                src={previewUrl}
                alt="Full expense"
                className="max-h-[70vh] w-auto object-contain rounded-lg"
              />
            </div>
          )}
        </DialogContent>
      </Dialog>
    </>
  );
}

export default ExpenseWizard;
