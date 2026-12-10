import { accessRequests } from "./copy/access-requests";
import { accessReview } from "./copy/access-review";
import { advances } from "./copy/advances";
import { assets } from "./copy/assets";
import { auth } from "./copy/auth";
import { chequeBooks } from "./copy/cheque-books";
import { chequeCalendar } from "./copy/cheque-calendar";
import { chequeTransitions } from "./copy/cheque-transitions";
import { cheques } from "./copy/cheques";
import { common } from "./copy/common";
import { discrepancies } from "./copy/discrepancies";
import { employeeParty } from "./copy/employee-party";
import { errors } from "./copy/errors";
import { finance } from "./copy/finance";
import { financeAccounts } from "./copy/finance-accounts";
import { financeCategories } from "./copy/finance-categories";
import { financeExpenses } from "./copy/finance-expenses";
import { financeImports } from "./copy/finance-imports";
import { financeParties } from "./copy/finance-parties";
import { financePayments } from "./copy/finance-payments";
import { financeReconcile } from "./copy/finance-reconcile";
import { financeReports } from "./copy/finance-reports";
import { guarantees } from "./copy/guarantees";
import { inventory } from "./copy/inventory";
import { me } from "./copy/me";
import { notifications } from "./copy/notifications";
import { offboarding } from "./copy/offboarding";
import { org } from "./copy/org";
import { orgMembers } from "./copy/org-members";
import { payslips } from "./copy/payslips";
import { people } from "./copy/people";
import { purchasesLinking } from "./copy/purchases-linking";
import { sales } from "./copy/sales";
import { shell } from "./copy/shell";
import { tipsPayout } from "./copy/tips-payout";
import { workLogs } from "./copy/work-logs";

/** Every copy area, in the order its keys are merged. A new file in ./copy is added here and to messages.test.ts. */
export const copyAreas = {
  common,
  shell,
  auth,
  me,
  notifications,
  errors,
  discrepancies,
  inventory,
  finance,
  financeExpenses,
  financeImports,
  financeCategories,
  financePayments,
  financeParties,
  financeAccounts,
  financeReconcile,
  financeReports,
  org,
  orgMembers,
  accessReview,
  offboarding,
  accessRequests,
  people,
  employeeParty,
  purchasesLinking,
  sales,
  cheques,
  chequeTransitions,
  chequeBooks,
  chequeCalendar,
  guarantees,
  payslips,
  workLogs,
  tipsPayout,
  advances,
  assets,
} as const;

export const messages = {
  fa: {
    ...common.fa,
    ...shell.fa,
    ...auth.fa,
    ...me.fa,
    ...notifications.fa,
    ...errors.fa,
    ...discrepancies.fa,
    ...inventory.fa,
    ...finance.fa,
    ...financeExpenses.fa,
    ...financeImports.fa,
    ...financeCategories.fa,
    ...financePayments.fa,
    ...financeParties.fa,
    ...financeAccounts.fa,
    ...financeReconcile.fa,
    ...financeReports.fa,
    ...org.fa,
    ...orgMembers.fa,
    ...accessReview.fa,
    ...offboarding.fa,
    ...accessRequests.fa,
    ...people.fa,
    ...employeeParty.fa,
    ...purchasesLinking.fa,
    ...sales.fa,
    ...cheques.fa,
    ...chequeTransitions.fa,
    ...chequeBooks.fa,
    ...chequeCalendar.fa,
    ...guarantees.fa,
    ...payslips.fa,
    ...workLogs.fa,
    ...tipsPayout.fa,
    ...advances.fa,
    ...assets.fa,
  },
  en: {
    ...common.en,
    ...shell.en,
    ...auth.en,
    ...me.en,
    ...notifications.en,
    ...errors.en,
    ...discrepancies.en,
    ...inventory.en,
    ...finance.en,
    ...financeExpenses.en,
    ...financeImports.en,
    ...financeCategories.en,
    ...financePayments.en,
    ...financeParties.en,
    ...financeAccounts.en,
    ...financeReconcile.en,
    ...financeReports.en,
    ...org.en,
    ...orgMembers.en,
    ...accessReview.en,
    ...offboarding.en,
    ...accessRequests.en,
    ...people.en,
    ...employeeParty.en,
    ...purchasesLinking.en,
    ...sales.en,
    ...cheques.en,
    ...chequeTransitions.en,
    ...chequeBooks.en,
    ...chequeCalendar.en,
    ...guarantees.en,
    ...payslips.en,
    ...workLogs.en,
    ...tipsPayout.en,
    ...advances.en,
    ...assets.en,
  },
} as const;

export type MessageKey = keyof typeof messages.en;
