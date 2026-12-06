import { useEffect, useState } from "react";
import type { ExpenseCategory } from "../model/categories";

/** The typed fields of the expense form. Each value is saved to the server draft. */
export function useExpenseWizardFields(categories: ExpenseCategory[]) {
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
  const [notes, setNotes] = useState<string>("");

  return {
    amount,
    setAmount,
    categoryId,
    setCategoryId,
    title,
    setTitle,
    purchaseAt,
    setPurchaseAt,
    accountId,
    setAccountId,
    toMoneyAccountId,
    setToMoneyAccountId,
    providerId,
    setProviderId,
    personPartyId,
    setPersonPartyId,
    periodFrom,
    setPeriodFrom,
    periodTo,
    setPeriodTo,
    siteId,
    setSiteId,
    paidAmount,
    setPaidAmount,
    paidAll,
    setPaidAll,
    dueOn,
    setDueOn,
    notes,
    setNotes,
  };
}

export type ExpenseWizardFields = ReturnType<typeof useExpenseWizardFields>;
