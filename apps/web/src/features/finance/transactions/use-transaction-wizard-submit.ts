import { useState } from "react";
import { useSubmitState } from "../../../components/wizards/WizardComponents";
import { applyServerErrors } from "../../../shared/forms";
import { TRANSACTION_WIZARD_SERVER_ERRORS } from "../model/transaction-wizard-form";
import type { useTransactionWizardDraft } from "./use-transaction-wizard-draft";
import type { TransactionWizardFields } from "./use-transaction-wizard-fields";
import type { TransactionWizardReceipt } from "./use-transaction-wizard-receipt";

/** Save all draft changes before posting the same financial record. */
export function useTransactionWizardSubmit({
  canSubmitStep2,
  fields,
  receipt,
  draft,
}: {
  canSubmitStep2: boolean;
  fields: TransactionWizardFields;
  receipt: TransactionWizardReceipt;
  draft: ReturnType<typeof useTransactionWizardDraft>;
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
        applyServerErrors(fields.form, error, TRANSACTION_WIZARD_SERVER_ERRORS);
        throw error;
      }
    });
    if (done) setComplete(true);
  });
  return { handleSubmit, submitState, complete };
}
