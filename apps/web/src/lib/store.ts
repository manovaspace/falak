import { balanceKey, parseBalanceKey } from "@falak/core";
import { useCallback, useMemo } from "react";
import { useCurrentUser, useModules, usePermissions } from "./auth";
import { useInventoryActions, useInventoryData } from "./data/inventory";
import { useReceiptActions } from "./data/receipts";
import type { MessageKey } from "./i18n";

export type Role = "developer" | "owner" | "admin" | "supervisor" | "staff";

/** Translation key for each product role's label. Owner reuses the owner tier label. */
export const ROLE_LABEL_KEYS: Record<Role, MessageKey> = {
  developer: "developer",
  owner: "memberTierOwner",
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

export type OperationAction = ActionType | "receipt";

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

export type { ReceiptCategory } from "./data/receipt-categories";

export type ReceiptStatus = "unpaid" | "partial" | "paid";

export type PaymentMethod = "cash" | "card" | "transfer" | "cheque" | "other";

/** One entry of a receipt's payment ledger. */
export type ReceiptPayment = {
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

export type Receipt = {
  id: string;
  /** Revision of the latest change; sent back as expected_version when editing. */
  version: number;
  title?: string;
  categoryId: string;
  categoryNameFA?: string;
  categoryNameEN?: string;
  amount: number;
  /** Calendar due date (YYYY-MM-DD); absent when the receipt has none. */
  dueOn?: string;
  /** Toman amount paid, derived from the unvoided payment ledger. */
  paid: number;
  /** Toman amount still owed; never negative. */
  remaining: number;
  status: ReceiptStatus;
  /** True when a due date has passed and money is still owed. */
  isOverdue: boolean;
  /** Payment ledger, oldest first; empty when nothing has been paid. */
  payments: ReceiptPayment[];
  quantity?: number;
  quantityUnit?: "kg" | "g" | "l" | "ml" | "count" | "pack";
  notes?: string;
  purchaseAt: string;
  uploaderSubject: string;
  /** Current name of the uploader; empty when unset. */
  uploaderName: string;
  /** Bank account that paid the receipt; absent when none was recorded. */
  payerAccountId?: string;
  payerAccountName?: string;
  /** Receiver the receipt was paid to; absent when none was recorded. */
  receiverId?: string;
  receiverName?: string;
  /** Absent when the receipt was recorded without a photo. */
  originalFilename?: string;
  mediaType?: string;
  fileSize?: number;
  createdAt: string;
};

/** What the receipt wizard collects; the API assigns id, uploader and timestamps. */
export type ReceiptDraft = {
  title?: string;
  categoryId: string;
  amount: number;
  /** Calendar due date (YYYY-MM-DD); omitted means no due date. */
  dueOn?: string;
  /** First payment, as a Toman amount; omitted means the receipt is unpaid. */
  paidAmount?: number;
  /** Method for `paidAmount`; the API assumes cash when omitted. */
  paymentMethod?: PaymentMethod;
  /** Paid-at instant for `paidAmount`; the API uses the purchase time when omitted. */
  paidAt?: string;
  /** Bank account that paid the receipt; required by the API when `paidAmount` is set. */
  payerAccountId?: string;
  /** Receiver the receipt was paid to; optional. */
  receiverId?: string;
  quantity?: number;
  quantityUnit?: Receipt["quantityUnit"];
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
  items: Item[];
  categories: NamedEntity[];
  locations: NamedEntity[];
  reasons: NamedEntity[];
  balances: Record<string, number>;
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

export function useStore(enabled = true) {
  const account = useCurrentUser();
  const permissions = usePermissions();
  const modules = useModules();
  const inventory = useInventoryData(
    enabled && Boolean(account) && modules.has("inventory"),
    permissions,
  );
  const actions = useInventoryActions(inventory.apiItems);
  const receiptActions = useReceiptActions();
  const { data } = inventory;

  const store = useMemo<Store>(() => {
    const knownUsers = account ? [account] : [];
    return {
      users: [...knownUsers, ...data.operators(knownUsers)],
      balancesVisible: inventory.canReadBalances && modules.has("inventory"),
      canManageCatalog: permissions.has("inventory.catalog.manage"),
      items: data.items,
      categories: data.categories,
      locations: data.locations,
      reasons: data.reasons,
      balances: data.balances,
    };
  }, [account, data, inventory.canReadBalances, permissions, modules]);

  const setActualBalance = useCallback(
    (requestId: string, itemId: string, locationId: string, actual: number) =>
      actions.adjustBalance(requestId, itemId, locationId, actual),
    [actions],
  );

  return {
    store,
    status: inventory.status,
    /** True when a capped inventory preload stopped before all rows loaded. */
    inventoryTruncated: inventory.truncated,
    refetch: inventory.refetch,
    addTransaction: actions.recordTransaction,
    setActualBalance,
    saveCatalogEntry: actions.saveEntry,
    setCatalogEntryActive: actions.setActive,
    createReceipt: receiptActions.createReceipt,
    recordPayment: receiptActions.recordPayment,
    voidPayment: receiptActions.voidPayment,
  };
}

/** The catalog slice a stock view reads; screens pass only this much. */
export type StockView = Pick<
  Store,
  "items" | "categories" | "locations" | "balances" | "balancesVisible"
>;

export function itemBalance(
  store: Pick<Store, "balances">,
  itemId: string,
  locationId?: string,
) {
  if (locationId) return store.balances[balanceKey(itemId, locationId)] || 0;
  return Object.entries(store.balances)
    .filter(([key]) => parseBalanceKey(key).itemId === itemId)
    .reduce((sum, [, value]) => sum + value, 0);
}

export function isLowStock(
  store: Pick<Store, "items" | "balances">,
  item: Item,
) {
  return (
    item.minStock !== undefined && itemBalance(store, item.id) <= item.minStock
  );
}

export function isOutOfStock(
  store: Pick<Store, "items" | "balances">,
  item: Item,
) {
  return itemBalance(store, item.id) <= 0;
}

export type StockStatus = "ok" | "low" | "out";

// Out of stock takes precedence over low stock, since an empty item is also
// at or below its threshold.
export function stockStatus(
  store: Pick<Store, "items" | "balances">,
  item: Item,
): StockStatus {
  if (isOutOfStock(store, item)) return "out";
  if (isLowStock(store, item)) return "low";
  return "ok";
}

// Items that need attention, grouped so each item appears in one group only.
export function stockAlerts(store: Pick<Store, "items" | "balances">) {
  return {
    out: store.items.filter((item) => stockStatus(store, item) === "out"),
    low: store.items.filter((item) => stockStatus(store, item) === "low"),
  };
}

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

export function matchesInventoryFilter(
  store: Store,
  item: Item,
  filter: InventoryFilter,
) {
  switch (filter) {
    case "all":
      return true;
    case "low":
      return isLowStock(store, item);
    case "out":
      return isOutOfStock(store, item);
  }
}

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
