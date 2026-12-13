import { useState } from "react";
import { useSubmitState } from "../../../components/wizards/WizardComponents";
import { applyServerErrors } from "../../../shared/forms";
import { EXPENSE_WIZARD_SERVER_ERRORS } from "../model/expense-wizard-form";
import type { useExpenseWizardDraft } from "./use-expense-wizard-draft";
import type { ExpenseWizardFields } from "./use-expense-wizard-fields";
import type { ExpenseWizardReceipt } from "./use-expense-wizard-receipt";

/** Save all draft changes before posting the same financial record. */
export function useExpenseWizardSubmit({
  canSubmitStep2,
  fields,
  receipt,
  draft,
}: {
  canSubmitStep2: boolean;
  fields: ExpenseWizardFields;
  receipt: ExpenseWizardReceipt;
  draft: ReturnType<typeof useExpenseWizardDraft>;
}) {
  const submitState = useSubmitState();
  const [complete, setComplete] = useState(false);
  const handleSubmit = fields.submit(async () => {
    if (
      (!canSubmitStep2 || receipt.hasCaptionErrors) &&
      !draft.postingUnresolved
    )
      return;
    fields.form.clearErrors("root");
    const done = await submitState.run(async () => {
      try {
        await receipt.waitForProcessing();
        await draft.post();
      } catch (error) {
        applyServerErrors(fields.form, error, EXPENSE_WIZARD_SERVER_ERRORS);
        throw error;
      }
    });
    if (done) setComplete(true);
  });
  return { handleSubmit, submitState, complete };
}
