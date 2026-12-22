import type { TransactionDraft as ApiTransactionDraft } from "../../../lib/api-types";
import { draftFromApi } from "../../../lib/transaction-draft";
import type { TransactionCategory } from "./categories";
import type { WizardInstallmentDraft } from "./installments";
import type { WizardItemLineDraft } from "./purchase-linking";
import type {
  AttachmentDefaults,
  AttachmentKind,
} from "./transaction-attachments";
import {
  type TransactionWizardFormValues,
  transactionWizardFormDefaults,
} from "./transaction-wizard-form";

export type WizardDraftAttachment = {
  id: string;
  kindOverride?: AttachmentKind;
  captionOverride?: string;
};

export type WizardDraftState = {
  version: 1;
  entryType: "in" | "out" | "transfer";
  step: 0 | 1 | 2;
  form: TransactionWizardFormValues;
  itemLines: WizardItemLineDraft[];
  installmentsEnabled: boolean;
  installments: WizardInstallmentDraft[];
  defaults: AttachmentDefaults;
  attachments: WizardDraftAttachment[];
  paymentMethodManual: boolean;
  paidAtManual: boolean;
};

/** Convert a legacy draft once without discarding its attachment metadata. */
export function legacyWizardDraftState(
  draft: ApiTransactionDraft,
): WizardDraftState {
  const mapped = draftFromApi(draft);
  return {
    version: 1,
    entryType: "out",
    step: mapped.step,
    form: {
      ...transactionWizardFormDefaults(),
      amount: mapped.amount,
      categoryId: mapped.categoryId,
      title: mapped.title,
      purchaseAt: mapped.purchaseAt,
      accountId: mapped.accountId,
      providerId: mapped.providerId,
      siteId: mapped.siteId,
      paidAmount: mapped.paidAmount,
      paidAll: mapped.paidAll,
      paymentMethod:
        mapped.paymentMethod === "card_on_pos"
          ? "card_to_card"
          : (mapped.paymentMethod ?? "cash"),
      paidAt: mapped.paidAt ?? mapped.purchaseAt,
      dueOn: mapped.dueOn,
      referenceNo: mapped.referenceNo ?? "",
      notes: mapped.notes,
    },
    itemLines: [],
    installmentsEnabled: false,
    installments: [],
    defaults: { kind: "receipt", caption: "" },
    attachments: (draft.attachments ?? []).map((item) => ({
      id: item.id,
      kindOverride: item.kind,
      captionOverride: item.caption ?? "",
    })),
    paymentMethodManual: true,
    paidAtManual: true,
  };
}

/** Exclude automatic initial field values from the unsaved-input check. */
export function hasWizardDraftInput(state: WizardDraftState): boolean {
  const { form } = state;
  return Boolean(
    state.attachments.length ||
      state.itemLines.length ||
      state.installments.length ||
      state.installmentsEnabled ||
      state.defaults.caption ||
      state.defaults.kind !== "receipt" ||
      state.entryType !== "out" ||
      state.paymentMethodManual ||
      state.paidAtManual ||
      form.amount ||
      form.title ||
      form.notes ||
      form.accountId ||
      form.toMoneyAccountId ||
      form.providerId ||
      form.personPartyId ||
      form.siteId ||
      form.paidAmount ||
      form.paidAll ||
      form.periodFrom ||
      form.periodTo ||
      form.dueOn ||
      form.referenceNo,
  );
}

/**
 * Clear any saved draft values whose core fields became `hidden` on the
 * selected category so a restored draft can be posted without hidden-field errors.
 */
export function sanitizeRestoredWizardDraft(
  state: WizardDraftState,
  category: Pick<TransactionCategory, "field_toggles"> | undefined,
): { state: WizardDraftState; clearedAny: boolean; clearAttachments: boolean } {
  if (!category || state.entryType === "transfer") {
    return { state, clearedAny: false, clearAttachments: false };
  }
  const toggles = category.field_toggles;
  let clearedAny = false;
  const form = { ...state.form };
  let itemLines = state.itemLines;
  let attachments = state.attachments;
  let clearAttachments = false;

  if (toggles.counterparty === "hidden" && form.providerId) {
    form.providerId = "";
    clearedAny = true;
  }
  if (toggles.person === "hidden" && form.personPartyId) {
    form.personPartyId = "";
    clearedAny = true;
  }
  if (toggles.site === "hidden" && form.siteId) {
    form.siteId = "";
    clearedAny = true;
  }
  if (toggles.period === "hidden" && (form.periodFrom || form.periodTo)) {
    form.periodFrom = "";
    form.periodTo = "";
    clearedAny = true;
  }
  if (toggles.item_lines === "hidden" && itemLines.length > 0) {
    itemLines = [];
    clearedAny = true;
  }
  if (toggles.attachment === "hidden") {
    clearAttachments = true;
    if (attachments.length > 0) {
      attachments = [];
      clearedAny = true;
    }
  }

  if (!clearedAny) {
    return { state, clearedAny: false, clearAttachments };
  }
  return {
    state: {
      ...state,
      form,
      itemLines,
      attachments,
    },
    clearedAny: true,
    clearAttachments,
  };
}
