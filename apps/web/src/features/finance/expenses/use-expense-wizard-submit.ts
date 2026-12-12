import type { EntryInstallmentInput } from "@falak/core/api/generated";
import { useState } from "react";
import { useSubmitState } from "../../../components/wizards/WizardComponents";
import type {
  CreateEntryKind,
  entryFieldVisibility,
} from "../../../lib/entry-rules";
import {
  draftToJsonInput,
  draftToMultipartInput,
  draftToPostInput,
} from "../../../lib/expense-draft";
import { normalizePurchaseInstant } from "../../../lib/expense-edit";
import type { ExpenseDraft } from "../../../lib/store";
import { applyServerErrors } from "../../../shared/forms";
import type {
  useEntryAttachmentActions,
  useExpenseDraftActions,
} from "../api/attachments";
import type { useCreateEntry, useCreateTransfer } from "../api/entries";
import { buildCreateEntryBody } from "../model/entry-input";
import { digitsToNumber } from "../model/expense-wizard";
import { EXPENSE_WIZARD_SERVER_ERRORS } from "../model/expense-wizard-form";
import {
  type WizardItemLineDraft,
  wizardLinesToEntryLines,
} from "../model/purchase-linking";
import type { useExpenseWizardDraft } from "./use-expense-wizard-draft";
import type { ExpenseWizardFields } from "./use-expense-wizard-fields";
import type { ExpenseWizardReceipt } from "./use-expense-wizard-receipt";

/** Submit: create the entry (or transfer), or post the server draft, then close the flow. */
export function useExpenseWizardSubmit({
  orgId,
  canWriteDrafts,
  entryType,
  canSubmitStep2,
  vis,
  showDueDate,
  itemLines,
  installments,
  inventoryEnabled,
  onSubmit,
  fields,
  receipt,
  draft,
  createEntry,
  createTransfer,
  draftActions,
  attachmentActions,
}: {
  orgId: string | null;
  canWriteDrafts: boolean;
  entryType: CreateEntryKind;
  canSubmitStep2: boolean;
  vis: ReturnType<typeof entryFieldVisibility>;
  showDueDate: boolean;
  itemLines: readonly WizardItemLineDraft[];
  installments?: EntryInstallmentInput[];
  inventoryEnabled: boolean;
  onSubmit: (draft: ExpenseDraft) => Promise<void>;
  fields: ExpenseWizardFields;
  receipt: ExpenseWizardReceipt;
  draft: ReturnType<typeof useExpenseWizardDraft>;
  createEntry: ReturnType<typeof useCreateEntry>;
  createTransfer: ReturnType<typeof useCreateTransfer>;
  draftActions: ReturnType<typeof useExpenseDraftActions>;
  attachmentActions: ReturnType<typeof useEntryAttachmentActions>;
}) {
  const {
    file,
    _originalFilename,
    hasServerFile,
    pickedFileRef,
    pendingFileRef,
    pendingRemoveFileRef,
    extraAttachments,
    primaryAttachmentKind,
    primaryAttachmentCaption,
  } = receipt;
  const { draftIdRef, draftRef, finishedRef, saveChainRef, setDraftId } = draft;

  const submitState = useSubmitState();
  const [complete, setComplete] = useState(false);

  const handleSubmit = fields.submit(async (values) => {
    if (!canSubmitStep2) return;
    const {
      accountId,
      toMoneyAccountId,
      title,
      purchaseAt,
      notes,
      categoryId,
      providerId,
      personPartyId,
      periodFrom,
      periodTo,
      siteId,
      dueOn,
      referenceNo,
      amount,
      paidAmount,
      paidAll,
      paymentMethod,
      paidAt,
    } = values;
    const parsedAmount = digitsToNumber(amount);
    const parsedPaid = digitsToNumber(paidAll ? amount : paidAmount);

    const purchaseIso =
      normalizePurchaseInstant(purchaseAt) || new Date().toISOString();
    const paidIso = normalizePurchaseInstant(paidAt) || purchaseIso;
    fields.form.clearErrors("root");
    const done = await submitState.run(async () => {
      try {
        await saveChainRef.current;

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

        if (entryType === "transfer") {
          const createdTransfer = await createTransfer.mutateAsync({
            money_account_id: accountId,
            to_money_account_id: toMoneyAccountId,
            amount: String(parsedAmount),
            occurred_at: purchaseIso,
            ...(title.trim() ? { title: title.trim() } : {}),
            ...(notes.trim() ? { notes: notes.trim() } : {}),
          });
          for (let idx = 0; idx < filesToUpload.length; idx += 1) {
            const item = filesToUpload[idx];
            if (!item) continue;
            await attachmentActions.addAttachment(createdTransfer.id, {
              file: item.file,
              kind: item.kind,
              ...(item.caption ? { caption: item.caption } : {}),
              position: idx,
            });
          }
          return;
        }

        const serializedLines = wizardLinesToEntryLines(itemLines, {
          entryType,
          inventoryEnabled,
        });

        const useLegacyDraftPost =
          entryType === "out" &&
          Boolean(
            draftIdRef.current && canWriteDrafts && hasServerFile && !file,
          ) &&
          !personPartyId &&
          !periodFrom &&
          !periodTo &&
          extraAttachments.length === 0 &&
          serializedLines.length === 0 &&
          (!installments || installments.length === 0) &&
          (parsedPaid <= 0 ||
            (paymentMethod !== "bank_transfer" &&
              paymentMethod !== "card_on_pos"));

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
              ...(referenceNo.trim()
                ? { referenceNo: referenceNo.trim() }
                : {}),
              notes,
              ...(serializedLines.length > 0 ? { lines: serializedLines } : {}),
              ...(installments && installments.length > 0
                ? { installments }
                : {}),
              ...(parsedPaid > 0 && accountId
                ? {
                    payment: {
                      moneyAccountId: accountId,
                      method: paymentMethod,
                      amount: String(parsedPaid),
                      paidAt: paidIso,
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
      } catch (error) {
        applyServerErrors(fields.form, error, EXPENSE_WIZARD_SERVER_ERRORS);
        throw error;
      }
    });
    if (done) {
      finishedRef.current = true;
      draftIdRef.current = null;
      setDraftId(null);
      setComplete(true);
    }
  });

  return { handleSubmit, submitState, complete };
}
