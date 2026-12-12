import type { EntryInstallmentInput } from "@falak/core/api/generated";
import { useRef, useState } from "react";
import { useSubmitState } from "../../../components/wizards/WizardComponents";
import type {
  CreateEntryKind,
  entryFieldVisibility,
} from "../../../lib/entry-rules";
import { draftToPostInput } from "../../../lib/expense-draft";
import { normalizePurchaseInstant } from "../../../lib/expense-edit";
import type { ExpenseDraft } from "../../../lib/store";
import { opsApi } from "../../../shared/api";
import { applyServerErrors } from "../../../shared/forms";
import type {
  useEntryAttachmentActions,
  useExpenseDraftActions,
} from "../api/attachments";
import type { useCreateEntry, useCreateTransfer } from "../api/entries";
import { buildCreateEntryBody } from "../model/entry-input";
import {
  type AttachmentKind,
  effectiveAttachmentCaption,
  effectiveAttachmentKind,
} from "../model/expense-attachments";
import { digitsToNumber } from "../model/expense-wizard";
import { EXPENSE_WIZARD_SERVER_ERRORS } from "../model/expense-wizard-form";
import {
  type WizardItemLineDraft,
  wizardLinesToEntryLines,
} from "../model/purchase-linking";
import type { useExpenseWizardDraft } from "./use-expense-wizard-draft";
import type { ExpenseWizardFields } from "./use-expense-wizard-fields";
import type { ExpenseWizardReceipt } from "./use-expense-wizard-receipt";

const LEGACY_SERVER_ID = "__legacy__";

type ResolvedUpload = {
  id: string;
  file: File;
  kind: AttachmentKind;
  caption: string;
};

/** Submit: create the entry (or transfer) once, upload attachments safely, and allow retry without duplicates. */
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
  const { attachmentsRef, defaults, updateAttachmentStatus, hasCaptionErrors } =
    receipt;
  const { draftIdRef, draftRef, finishedRef, saveChainRef, setDraftId } = draft;

  const submitState = useSubmitState();
  const [complete, setComplete] = useState(false);
  const submittedEntryRef = useRef<{
    id: string;
    uploadedIds: Set<string>;
  } | null>(null);

  async function resolveFilesToUpload(): Promise<ResolvedUpload[]> {
    const items = attachmentsRef.current;
    const result: ResolvedUpload[] = [];
    for (const item of items) {
      let file = item.file;
      if (!file && item.serverId && draftIdRef.current) {
        const blob =
          item.serverId === LEGACY_SERVER_ID
            ? await draftActions.downloadFile(draftIdRef.current)
            : await opsApi.downloadExpenseDraftAttachmentFile(
                draftIdRef.current,
                item.serverId,
              );
        file = new File([blob], item.name || "attachment", {
          type: blob.type || item.mimeType || "application/octet-stream",
        });
      }
      if (!file) continue;
      result.push({
        id: item.id,
        file,
        kind: effectiveAttachmentKind(item, defaults),
        caption: effectiveAttachmentCaption(item, defaults).trim(),
      });
    }
    return result;
  }

  async function uploadRemainingAttachments(
    entryId: string,
    items: readonly ResolvedUpload[],
    startPosition: number,
  ) {
    const tracker = submittedEntryRef.current;
    for (let idx = 0; idx < items.length; idx += 1) {
      const item = items[idx];
      if (!item) continue;
      if (tracker?.uploadedIds.has(item.id)) continue;

      updateAttachmentStatus(item.id, "uploading");
      try {
        await attachmentActions.addAttachment(entryId, {
          file: item.file,
          kind: item.kind,
          ...(item.caption ? { caption: item.caption } : {}),
          position: startPosition + idx,
        });
        tracker?.uploadedIds.add(item.id);
        updateAttachmentStatus(item.id, "saved");
      } catch (err) {
        updateAttachmentStatus(
          item.id,
          "error",
          err instanceof Error ? err.message : undefined,
        );
        throw err;
      }
    }
  }

  const handleSubmit = fields.submit(async (values) => {
    if (!canSubmitStep2 || hasCaptionErrors) return;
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
        const filesToUpload = await resolveFilesToUpload();

        if (entryType === "transfer") {
          let transferId = submittedEntryRef.current?.id;
          if (!transferId) {
            const createdTransfer = await createTransfer.mutateAsync({
              money_account_id: accountId,
              to_money_account_id: toMoneyAccountId,
              amount: String(parsedAmount),
              occurred_at: purchaseIso,
              ...(title.trim() ? { title: title.trim() } : {}),
              ...(notes.trim() ? { notes: notes.trim() } : {}),
            });
            transferId = createdTransfer.id;
            submittedEntryRef.current = {
              id: transferId,
              uploadedIds: new Set(),
            };
          }
          await uploadRemainingAttachments(transferId, filesToUpload, 0);
          if (draftIdRef.current && canWriteDrafts) {
            const id = draftIdRef.current;
            draftIdRef.current = null;
            setDraftId(null);
            await draftActions.deleteDraft(id).catch(() => undefined);
          }
          return;
        }

        const serializedLines = wizardLinesToEntryLines(itemLines, {
          entryType,
          inventoryEnabled,
        });

        const singleServerItem =
          attachmentsRef.current.length === 1 &&
          attachmentsRef.current[0]?.serverId !== undefined
            ? attachmentsRef.current[0]
            : null;
        const canUseLegacyDraftPost =
          submittedEntryRef.current === null &&
          entryType === "out" &&
          Boolean(draftIdRef.current && canWriteDrafts && singleServerItem) &&
          effectiveAttachmentKind(singleServerItem!, defaults) === "receipt" &&
          !effectiveAttachmentCaption(singleServerItem!, defaults).trim() &&
          !personPartyId &&
          !periodFrom &&
          !periodTo &&
          serializedLines.length === 0 &&
          (!installments || installments.length === 0) &&
          (parsedPaid <= 0 ||
            (paymentMethod !== "bank_transfer" &&
              paymentMethod !== "card_on_pos"));

        if (canUseLegacyDraftPost && draftIdRef.current) {
          await draftActions.postDraft(
            draftIdRef.current,
            draftToPostInput(draftRef.current),
          );
          return;
        }

        if (orgId) {
          const [firstAttachment, ...remainingAttachments] = filesToUpload;
          let entryId = submittedEntryRef.current?.id;

          if (!entryId) {
            const created = await createEntry.mutateAsync(
              buildCreateEntryBody({
                type: entryType,
                categoryId,
                amount: String(parsedAmount),
                title,
                occurredAt: purchaseIso,
                ...(vis.period !== "hidden" && periodFrom
                  ? { periodFrom }
                  : {}),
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
                ...(serializedLines.length > 0
                  ? { lines: serializedLines }
                  : {}),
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
            entryId = created.id;
            submittedEntryRef.current = {
              id: entryId,
              uploadedIds: new Set(firstAttachment ? [firstAttachment.id] : []),
            };
            if (firstAttachment) {
              updateAttachmentStatus(firstAttachment.id, "saved");
            }
          }

          await uploadRemainingAttachments(entryId, remainingAttachments, 1);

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
          file: filesToUpload[0]?.file,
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
