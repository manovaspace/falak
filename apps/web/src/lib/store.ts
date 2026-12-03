import { useCallback, useMemo } from "react";
import { useCurrentUser, useModules, usePermissions } from "./auth";
import { useExpenseActions } from "./data/expenses";
import { useInventoryActions } from "./data/inventory";
import { wasteReasons } from "./data/mappers";
import type { MessageKey } from "./i18n";

export type Role = "developer" | "owner" | "admin" | "supervisor" | "staff";

/** Translation key for each product role's label. The product role Owner is not the organization tier. */
export const ROLE_LABEL_KEYS: Record<Role, MessageKey> = {
  developer: "developer",
  owner: "roleOwner",
  admin: "admin",
  supervisor: "supervisor",
  staff: "staff",
};
export type ActionType =
  | "receive"
  | "transfer"
  | "waste"
  | "consume"
  | "adjust";

export type OperationAction = ActionType | "expense";

export type User = {
  id: string;
  name: {
    fa: string;
    en: string;
  };
  phone: string;
  role: Role;
  active: boolean;
};

export type Item = {
  id: string;
  name: {
    fa: string;
    en: string;
  };
  categoryId: string;
  unit: "kg" | "liter" | "each" | "pack";
  condition: "freezer" | "fridge" | "ambient";
  glyph: string;
  // Slug of the item's logo in the food set (see lib/item-logos.ts).
  imageSlug?: string | null;
  color: "sage" | "gold" | "sand" | "blue" | "rose" | "clay";
  active: boolean;
  // Low-stock threshold in the item's unit, compared with the total balance.
  // Undefined means no threshold has been set for this item.
  minStock?: number;
  // Total stock across the caller's readable locations. Undefined when the
  // caller may not read balances; never read an absent value as zero.
  stock?: number;
  stockStatus?: "NEGATIVE_STOCK" | "OUT_OF_STOCK" | "LOW_STOCK" | "NORMAL";
};

export type NamedEntity = {
  id: string;
  siteId?: string;
  name: {
    fa: string;
    en: string;
  };
  active: boolean;
  // Items with non-zero stock at this location; undefined when not readable.
  itemCount?: number;
  type?: "waste" | "consume" | "adjust" | "freezer" | "fridge" | "ambient";
  isOther?: boolean;
};

export type MovementLine = {
  itemId: string;
  quantity: number;
  from?: string;
  to?: string;
  destination?: string;
  reasonId?: string;
  reason?: string;
  description?: string;
};

export type Transaction = {
  id: string;
  type: ActionType;
  userId: string;
  createdAt: string;
  timestamp?: string;
  locationId?: string;
  lines: MovementLine[];
  flagged?: boolean;
};

export type {
  Attachment,
  EntryType,
  Valuation,
} from "@falak/core/api/generated";
export type { ExpenseCategory } from "./data/expense-categories";

export type ExpenseStatus = "unpaid" | "partial" | "paid";

export type PaymentMethod = "cash" | "card" | "transfer" | "cheque" | "other";

/** One entry of a expense's payment ledger. */
export type ExpensePayment = {
  id: string;
  /** Paid Toman amount as a number. */
  amount: number;
  paidAt: string;
  recordedAt: string;
  method: PaymentMethod;
  reference?: string;
  note?: string;
  /** Current name of the recorder; empty when unset. */
  recordedByName: string;
  /** Set once the payment is voided; the row stays in the ledger. */
  voidedAt?: string;
  voidReason?: string;
};

export type Expense = {
  id: string;
  /** M1 unified entry type; legacy expenses default to `"out"`. */
  type?: "in" | "out" | "transfer" | "opening" | "adjustment" | "reversal";
  /** Financial nature derived from the entry's category when present. */
  nature?: string;
  /** Revision of the latest change; sent back as expected_version when editing. */
  version: number;
  /** Lifecycle status: draft, posted, or terminal void. */
  recordStatus?: "draft" | "posted" | "void";
  title?: string;
  categoryId: string;
  categoryNameFA?: string;
  categoryNameEN?: string;
  amount: number;
  /** Calendar due date (YYYY-MM-DD); absent when the expense has none. */
  dueOn?: string;
  /** Period range (YYYY-MM-DD); used by rent, utilities, payroll, and similar categories. */
  periodFrom?: string;
  periodTo?: string;
  /** Toman amount paid, derived from the unvoided payment ledger. */
  paid: number;
  /** Toman amount still owed; never negative. */
  remaining: number;
  status: ExpenseStatus;
  /** True when a due date has passed and money is still owed. */
  isOverdue: boolean;
  /** Payment ledger, oldest first; empty when nothing has been paid. */
  payments: ExpensePayment[];
  quantity?: number;
  quantityUnit?: "kg" | "g" | "l" | "ml" | "count" | "pack";
  notes?: string;
  purchaseAt: string;
  uploaderSubject: string;
  /** Current name of the uploader; empty when unset. */
  uploaderName: string;
  /** Finance account the expense was paid from; absent when none was recorded. */
  accountId?: string;
  accountName?: string;
  /** Source money account for M1 entries and transfers. */
  moneyAccountId?: string;
  moneyAccountName?: string;
  /** Destination money account for `transfer` entries. */
  toMoneyAccountId?: string;
  toMoneyAccountName?: string;
  /** Provider the expense was paid to; absent when none was recorded. */
  providerId?: string;
  providerName?: string;
  /** Counterparty party id and display name for M1 entries. */
  counterpartyPartyId?: string;
  counterpartyName?: string;
  /** Person party id and display name for staff/owner/courier categories. */
  personPartyId?: string;
  personName?: string;
  /** Owning site; absent when the expense is organization-wide. */
  siteId?: string;
  /** Absent when the expense was recorded without a photo. */
  originalFilename?: string;
  mediaType?: string;
  fileSize?: number;
  /** Multi-file captioned attachments on M1 entries. */
  attachments?: import("@falak/core/api/generated").Attachment[];
  attachmentCount?: number;
  hasReceipt?: boolean;
  /** Reference-unit valuation snapshots (USD, GOLD_18K_GRAM). */
  valuations?: import("@falak/core/api/generated").Valuation[];
  /** Server-evaluated allowed actions for this entry. */
  allowedActions?: string[];
  voidedAt?: string;
  voidReason?: string;
  createdAt: string;
};

/** What the expense wizard collects; the API assigns id, uploader and timestamps. */
export type ExpenseDraft = {
  title?: string;
  categoryId: string;
  amount: number;
  /** Calendar due date (YYYY-MM-DD); omitted means no due date. */
  dueOn?: string;
  /** First payment, as a Toman amount; omitted means the expense is unpaid. */
  paidAmount?: number;
  /** Method for `paidAmount`; the API assumes cash when omitted. */
  paymentMethod?: PaymentMethod;
  /** Paid-at instant for `paidAmount`; the API uses the purchase time when omitted. */
  paidAt?: string;
  /** Finance account the expense was paid from; required by the API when `paidAmount` is set. */
  accountId?: string;
  /** Provider the expense was paid to; optional. */
  providerId?: string;
  /** Owning site; optional (omit for organization-wide). */
  siteId?: string;
  quantity?: number;
  quantityUnit?: Expense["quantityUnit"];
  notes?: string;
  purchaseAt: string;
  file?: File;
};

export type Store = {
  /** False when the role cannot read balances (the server still enforces stock limits). */
  balancesVisible: boolean;
  /** True when the role may create and edit catalog entries and thresholds. */
  canManageCatalog: boolean;
  users: User[];
  reasons: NamedEntity[];
};

export type CatalogEntry =
  | { kind: "items"; value: Item }
  | { kind: "categories" | "locations" | "reasons"; value: NamedEntity };

export type CatalogKind = CatalogEntry["kind"];

/** Catalog writes go to the API; screens only see these two operations. */
export interface CatalogActions {
  save: (entry: CatalogEntry, creating: boolean) => Promise<void>;
  setActive: (kind: CatalogKind, id: string, active: boolean) => Promise<void>;
}

export function useStore() {
  const account = useCurrentUser();
  const permissions = usePermissions();
  const modules = useModules();
  const actions = useInventoryActions();
  const expenseActions = useExpenseActions();

  const store = useMemo<Store>(
    () => ({
      users: account ? [account] : [],
      balancesVisible:
        permissions.has("inventory.balance.read") && modules.has("inventory"),
      canManageCatalog: permissions.has("inventory.catalog.manage"),
      reasons: wasteReasons(),
    }),
    [account, permissions, modules],
  );

  const setActualBalance = useCallback(
    (requestId: string, itemId: string, locationId: string, actual: number) =>
      actions.adjustBalance(requestId, itemId, locationId, actual),
    [actions],
  );

  return {
    store,
    addTransaction: actions.recordTransaction,
    setActualBalance,
    saveCatalogEntry: actions.saveEntry,
    setCatalogEntryActive: actions.setActive,
    createExpense: expenseActions.createExpense,
    recordPayment: expenseActions.recordPayment,
    voidPayment: expenseActions.voidPayment,
  };
}

export type StockStatus = "ok" | "low" | "out";

export type ItemMovement = {
  transaction: Transaction;
  line: MovementLine;
};

// Transactions are newest first, so the result keeps that order.
export function itemMovements(
  transactions: Transaction[],
  itemId: string,
): ItemMovement[] {
  return transactions.flatMap((transaction) =>
    transaction.lines
      .filter((line) => line.itemId === itemId)
      .map((line) => ({ transaction, line })),
  );
}

export type InventoryFilter = "all" | "low" | "out";

export const ALL_FILTER_VALUE = "all";

export type ActivityFilter = {
  /** Operation types to include; empty means every type. */
  types: ActionType[];
  itemIds: string[];
  userId: string;
  categoryId?: string;
  locationId?: string;
  /** Waste/usage reason code. */
  reasonId?: string;
};

export const defaultActivityFilter: ActivityFilter = {
  types: [],
  itemIds: [],
  userId: ALL_FILTER_VALUE,
  categoryId: ALL_FILTER_VALUE,
  locationId: ALL_FILTER_VALUE,
  reasonId: ALL_FILTER_VALUE,
};
