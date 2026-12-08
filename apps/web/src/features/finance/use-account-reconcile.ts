"use client";

import type { ReconcileMoneyAccountInput } from "@falak/core/api/generated";
import { useState } from "react";
import type { MessageKey } from "../../lib/i18n";
import { useCan } from "../../shared/capabilities";
import {
  useMoneyAccountReconciliations,
  useReconcileMoneyAccount,
} from "./api/account-reconciliations";
import type { MoneyAccount } from "./model/money-accounts";
import { reconcileErrorKey } from "./reconcile-error";

/** The last saved reconciliation, shown as an inline notice on the detail view. */
export type ReconcileSaved = {
  differenceMinor: number;
  discrepancyId?: string;
};

/**
 * State and API of the reconcile flow in the account sheet: whether the
 * account can be reconciled, the form's submit state, the save error, the
 * last saved notice and the history. Gates use the capability manifest and
 * the server's `allowed_actions`; tip-box accounts never reconcile here.
 */
export function useAccountReconcile({
  account,
  accountId,
  historyEnabled,
}: {
  account: MoneyAccount | undefined;
  accountId: string | null;
  historyEnabled: boolean;
}) {
  const can = useCan();
  const reconcile = useReconcileMoneyAccount();
  const history = useMoneyAccountReconciliations(
    accountId ?? "",
    accountId !== null && historyEnabled,
  );
  const [canSubmit, setCanSubmit] = useState(false);
  const [error, setError] = useState<MessageKey | null>(null);
  const [saved, setSaved] = useState<ReconcileSaved | null>(null);

  const canReconcile =
    can("finance.accounts.reconcile") &&
    account !== undefined &&
    !account.isTipBox &&
    (account.allowedActions === undefined ||
      account.allowedActions.includes("reconcile"));

  /** Saves the counted balance; `onSaved` runs once the server has recorded it. */
  const submit = (body: ReconcileMoneyAccountInput, onSaved: () => void) => {
    if (!account) return;
    setError(null);
    reconcile.mutate(
      { id: account.id, body },
      {
        onSuccess: (row) => {
          setSaved({
            differenceMinor: row.differenceMinor,
            discrepancyId: row.discrepancyId,
          });
          onSaved();
        },
        onError: (failure) => setError(reconcileErrorKey(failure)),
      },
    );
  };

  /** Clears the transient state when the sheet closes or the form is left. */
  const reset = () => {
    setError(null);
    setSaved(null);
    setCanSubmit(false);
  };

  const start = () => {
    setError(null);
    setCanSubmit(false);
  };

  return {
    canReconcile,
    canSubmit,
    setCanSubmit,
    pending: reconcile.isPending,
    error,
    saved,
    history,
    submit,
    reset,
    start,
  };
}
