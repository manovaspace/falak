import type { ExpenseDraft as ApiExpenseDraft } from "@falak/core/api/generated";
import { draftFromApi } from "../../../lib/expense-draft";
import type { AttachmentDefaults, AttachmentKind } from "./expense-attachments";
import {
  type ExpenseWizardFormValues,
  expenseWizardFormDefaults,
} from "./expense-wizard-form";
import type { WizardInstallmentDraft } from "./installments";
import type { WizardItemLineDraft } from "./purchase-linking";

export type WizardDraftAttachment = {
  id: string;
  kindOverride?: AttachmentKind;
  captionOverride?: string;
};

export type WizardDraftState = {
  version: 1;
  entryType: "in" | "out" | "transfer";
  step: 0 | 1 | 2;
  form: ExpenseWizardFormValues;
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
  draft: ApiExpenseDraft,
): WizardDraftState {
  const mapped = draftFromApi(draft);
  return {
    version: 1,
    entryType: "out",
    step: mapped.step,
    form: {
      ...expenseWizardFormDefaults(),
      amount: mapped.amount,
      categoryId: mapped.categoryId,
      title: mapped.title,
      purchaseAt: mapped.purchaseAt,
      accountId: mapped.accountId,
      providerId: mapped.providerId,
      siteId: mapped.siteId,
      paidAmount: mapped.paidAmount,
      paidAll: mapped.paidAll,
      paymentMethod: mapped.paymentMethod ?? "cash",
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
