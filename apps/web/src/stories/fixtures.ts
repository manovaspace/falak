import type { Expense, ExpensePayment } from "../lib/store";

/** Sample data for stories only. Ids and amounts are invented. */
export const CATEGORY_INGREDIENTS = "c1111111-1111-1111-1111-111111111111";
export const CATEGORY_PRODUCE = "c2222222-2222-2222-2222-222222222222";

const payment: ExpensePayment = {
  id: "p-1",
  amount: 4_500_000,
  paidAt: "2026-10-07T09:00:00Z",
  recordedAt: "2026-10-07T09:05:00Z",
  method: "transfer",
  recordedByName: "علی",
};

const base: Expense = {
  id: "r-1",
  version: 1,
  title: "خرید هفتگی مواد اولیه",
  categoryId: CATEGORY_INGREDIENTS,
  amount: 10_000_000,
  paid: 0,
  remaining: 10_000_000,
  status: "unpaid",
  isOverdue: false,
  payments: [],
  purchaseAt: "2026-10-03T10:00:00Z",
  uploaderSubject: "u-1",
  uploaderName: "علی",
  createdAt: "2026-10-03T10:00:00Z",
};

export const expenseUnpaid: Expense = base;

export const expensePartial: Expense = {
  ...base,
  id: "r-2",
  title: "خرید میوه و سبزیجات",
  categoryId: CATEGORY_PRODUCE,
  amount: 10_000_000,
  paid: 3_000_000,
  remaining: 7_000_000,
  status: "partial",
  payments: [payment],
};

export const expensePaid: Expense = {
  ...base,
  id: "r-3",
  title: "خرید از بازار",
  amount: 4_500_000,
  paid: 4_500_000,
  remaining: 0,
  status: "paid",
  payments: [payment],
};

export const expenseOverdue: Expense = {
  ...base,
  id: "r-4",
  title: "خرید تجهیزات آشپزخانه",
  dueOn: "2026-10-20",
  amount: 6_000_000,
  paid: 2_400_000,
  remaining: 3_600_000,
  status: "partial",
  isOverdue: true,
  payments: [payment],
};

export const expenseWithoutTitle: Expense = {
  ...base,
  id: "r-5",
  title: undefined,
  amount: 1_200_000,
};
