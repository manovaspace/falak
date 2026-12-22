import type {
  Account as ApiFinanceAccount,
  AccountDetail as ApiFinanceAccountDetail,
} from "@falak/core/api/generated";
import { type PartySummary, partySummaryToUi } from "./mappers";

/** Finance account (who the transaction was paid from) in the UI shape. */
export type FinanceAccount = {
  id: string;
  holderName: string;
  bankName: string;
  /** Account or card reference; absent when none was recorded. */
  accountRef?: string;
  isActive: boolean;
};

/** Finance account with the summary of the transactions that name it. */
export type FinanceAccountDetail = FinanceAccount & {
  summary: PartySummary;
};

export type FinanceAccountInput = {
  holderName: string;
  bankName: string;
  accountRef?: string;
};

/** Partial edit; an empty optional string clears the stored value. */
export type FinanceAccountPatch = {
  holderName?: string;
  bankName?: string;
  accountRef?: string | null;
  isActive?: boolean;
};

export function financeAccountToUi(account: ApiFinanceAccount): FinanceAccount {
  return {
    id: account.id,
    holderName: account.holder_name,
    bankName: account.bank_name,
    accountRef: account.account_ref ?? undefined,
    isActive: account.is_active,
  };
}

/** Label of a finance account everywhere it is named: holder name · bank name. */
export function financeAccountLabel(account: {
  holderName: string;
  bankName: string;
}): string {
  return `${account.holderName} · ${account.bankName}`;
}

/** Last four characters of an account or card reference, shown after the "ending in" label. */
export function accountRefEnding(accountRef: string): string {
  return accountRef.replace(/[\s-]/g, "").slice(-4);
}

export function financeAccountDetailToUi(
  account: ApiFinanceAccountDetail,
): FinanceAccountDetail {
  return {
    ...financeAccountToUi(account),
    summary: partySummaryToUi(account.summary),
  };
}
