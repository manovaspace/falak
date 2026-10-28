import { balanceKey, parseBalanceKey } from "@fryto/ops-core";
import { useCallback, useEffect, useMemo, useState } from "react";
import { useCurrentUser } from "./auth";
import { useInventoryActions, useInventoryData } from "./data/inventory";
import { createDemoStore, DEMO_SEED_VERSION } from "./demo-seed";

export type Role = "developer" | "admin" | "supervisor" | "staff";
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
  pin: string;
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
  color: "sage" | "gold" | "sand" | "blue" | "rose" | "clay";
  active: boolean;
  // Low-stock threshold in the item's unit, compared with the total balance.
  // Undefined means no threshold has been set for this item.
  minStock?: number;
};

export type NamedEntity = {
  id: string;
  name: {
    fa: string;
    en: string;
  };
  active: boolean;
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

export type Message = {
  id: string;
  userId: string;
  title: {
    fa: string;
    en: string;
  };
  body: {
    fa: string;
    en: string;
  };
  createdAt: string;
  read: boolean;
};

export {
  RECEIPT_CATEGORIES,
  type ReceiptCategory,
} from "./receipt-categories";

export type Receipt = {
  id: string;
  title?: string;
  categoryId: string;
  amount: number;
  quantity?: number;
  quantityUnit?: "kg" | "g" | "l" | "ml" | "count" | "pack";
  notes?: string;
  purchaseAt: string;
  uploaderSubject: string;
  payerId?: string;
  originalFilename: string;
  mediaType: string;
  fileSize: number;
  imageData?: string;
  createdAt: string;
};

export type Store = {
  users: User[];
  items: Item[];
  categories: NamedEntity[];
  locations: NamedEntity[];
  reasons: NamedEntity[];
  transactions: Transaction[];
  messages: Message[];
  balances: Record<string, number>;
  receipts: Receipt[];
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

/**
 * Parts of the store that still live in the browser: people, messages and
 * receipts. Inventory comes from the API and is never persisted locally.
 */
export type LocalStore = Pick<Store, "users" | "messages" | "receipts">;

const KEY = `fryto-store-v${DEMO_SEED_VERSION}`;
const LEGACY_KEYS = ["fryto-store-v1"];

function pickLocal(store: Store): LocalStore {
  return {
    users: store.users,
    messages: store.messages,
    receipts: store.receipts,
  };
}

function loadLocal(): LocalStore {
  const demo = pickLocal(createDemoStore());
  if (typeof window === "undefined") return demo;
  try {
    for (const legacy of LEGACY_KEYS) localStorage.removeItem(legacy);
    const stored = localStorage.getItem(KEY);
    if (!stored) return demo;
    const parsed = JSON.parse(stored) as Partial<Store>;
    const receipts = (parsed.receipts ?? demo.receipts).map((receipt) =>
      receipt.imageData
        ? receipt
        : {
            ...receipt,
            imageData: demo.receipts.find((seed) => seed.id === receipt.id)
              ?.imageData,
          },
    );
    return {
      users: parsed.users ?? demo.users,
      messages: parsed.messages ?? demo.messages,
      receipts,
    };
  } catch {
    return demo;
  }
}

function saveLocal(local: LocalStore) {
  if (typeof window === "undefined") return;
  try {
    localStorage.setItem(KEY, JSON.stringify(local));
  } catch {}
}

export function useStore() {
  const account = useCurrentUser();
  const [local, setLocalState] = useState<LocalStore>(loadLocal);
  const inventory = useInventoryData(Boolean(account));
  const actions = useInventoryActions(inventory.apiItems);
  const { data } = inventory;

  useEffect(() => {
    if (typeof window !== "undefined") setLocalState(loadLocal());
  }, []);

  const store = useMemo<Store>(
    () => ({
      users: [...local.users, ...data.operators(local.users)],
      messages: local.messages,
      receipts: local.receipts,
      items: data.items,
      categories: data.categories,
      locations: data.locations,
      reasons: data.reasons,
      transactions: data.transactions,
      balances: data.balances,
    }),
    [local, data],
  );

  const update = useCallback((updater: (current: LocalStore) => LocalStore) => {
    setLocalState((current) => {
      const next = updater(current);
      saveLocal(next);
      return next;
    });
  }, []);

  const setActualBalance = useCallback(
    (itemId: string, locationId: string, actual: number) =>
      actions.adjustBalance(crypto.randomUUID(), itemId, locationId, actual),
    [actions],
  );

  const addReceipt = useCallback(
    (receipt: Omit<Receipt, "id" | "createdAt">) => {
      const newReceipt: Receipt = {
        ...receipt,
        id: `rc-${Date.now()}-${Math.floor(Math.random() * 1000)}`,
        createdAt: new Date().toISOString(),
      };
      update((current) => ({
        ...current,
        receipts: [newReceipt, ...(current.receipts || [])],
      }));
      return newReceipt;
    },
    [update],
  );

  const deleteReceipt = useCallback(
    (id: string) => {
      update((current) => ({
        ...current,
        receipts: (current.receipts || []).filter((r) => r.id !== id),
      }));
    },
    [update],
  );

  return {
    store,
    status: inventory.status,
    refetch: inventory.refetch,
    update,
    addTransaction: actions.recordTransaction,
    setActualBalance,
    saveCatalogEntry: actions.saveEntry,
    setCatalogEntryActive: actions.setActive,
    addReceipt,
    deleteReceipt,
  };
}

export function addReceiptToStore(
  store: LocalStore,
  receipt: Receipt,
): LocalStore {
  return {
    ...store,
    receipts: [receipt, ...(store.receipts || [])],
  };
}

export function deleteReceiptFromStore(
  store: LocalStore,
  receiptId: string,
): LocalStore {
  return {
    ...store,
    receipts: (store.receipts || []).filter((r) => r.id !== receiptId),
  };
}

export function markMessageRead(
  store: LocalStore,
  messageId: string,
): LocalStore {
  return {
    ...store,
    messages: store.messages.map((message) =>
      message.id === messageId ? { ...message, read: true } : message,
    ),
  };
}

export function itemBalance(store: Store, itemId: string, locationId?: string) {
  if (locationId) return store.balances[balanceKey(itemId, locationId)] || 0;
  return Object.entries(store.balances)
    .filter(([key]) => parseBalanceKey(key).itemId === itemId)
    .reduce((sum, [, value]) => sum + value, 0);
}

export function updateUser(
  store: LocalStore,
  userId: string,
  patch: Partial<Pick<User, "role" | "phone" | "active">>,
): LocalStore {
  return {
    ...store,
    users: store.users.map((user) =>
      user.id === userId ? { ...user, ...patch } : user,
    ),
  };
}

export function isLowStock(store: Store, item: Item) {
  return (
    item.minStock !== undefined && itemBalance(store, item.id) <= item.minStock
  );
}

export function isOutOfStock(store: Store, item: Item) {
  return itemBalance(store, item.id) <= 0;
}

export type StockStatus = "ok" | "low" | "out";

// Out of stock takes precedence over low stock, since an empty item is also
// at or below its threshold.
export function stockStatus(store: Store, item: Item): StockStatus {
  if (isOutOfStock(store, item)) return "out";
  if (isLowStock(store, item)) return "low";
  return "ok";
}

// Items that need attention, grouped so each item appears in one group only.
export function stockAlerts(store: Store) {
  return {
    out: store.items.filter((item) => stockStatus(store, item) === "out"),
    low: store.items.filter((item) => stockStatus(store, item) === "low"),
  };
}

export type ItemMovement = {
  transaction: Transaction;
  line: MovementLine;
};

// Transactions are stored newest first, so the result keeps that order.
export function itemMovements(store: Store, itemId: string): ItemMovement[] {
  return store.transactions.flatMap((transaction) =>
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
  type: ActionType | typeof ALL_FILTER_VALUE;
  itemIds: string[];
  userId: string;
  categoryId?: string;
};

export const defaultActivityFilter: ActivityFilter = {
  type: ALL_FILTER_VALUE,
  itemIds: [],
  userId: ALL_FILTER_VALUE,
  categoryId: ALL_FILTER_VALUE,
};

export function filterTransactions(
  transactions: Transaction[],
  filter: ActivityFilter,
  store?: Store,
) {
  return transactions.filter(
    (transaction) =>
      (filter.type === ALL_FILTER_VALUE || transaction.type === filter.type) &&
      (filter.userId === ALL_FILTER_VALUE ||
        transaction.userId === filter.userId) &&
      (filter.itemIds.length === 0 ||
        transaction.lines.some((line) =>
          filter.itemIds.includes(line.itemId),
        )) &&
      (!filter.categoryId ||
        filter.categoryId === ALL_FILTER_VALUE ||
        (store &&
          transaction.lines.some((line) => {
            const itm = store.items.find((i) => i.id === line.itemId);
            return itm?.categoryId === filter.categoryId;
          }))),
  );
}

// Counts transactions recorded since the start of the local calendar day.
export function todayTransactionCounts(
  store: Store,
  now: Date = new Date(),
): Record<ActionType, number> {
  const startOfDay = new Date(now);
  startOfDay.setHours(0, 0, 0, 0);
  const counts: Record<ActionType, number> = {
    receive: 0,
    transfer: 0,
    waste: 0,
    consume: 0,
    adjust: 0,
  };
  for (const transaction of store.transactions) {
    const txDate = transaction.createdAt || transaction.timestamp;
    if (txDate && new Date(txDate) >= startOfDay) {
      counts[transaction.type] += 1;
    }
  }
  return counts;
}
