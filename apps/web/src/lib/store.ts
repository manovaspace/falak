import { balanceKey, parseBalanceKey } from "@fryto/ops-core";
import { useCallback, useEffect, useState } from "react";
import { type MovementBatchInput, opsApi } from "./api";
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
  unit: "kg" | "liter" | "each";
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

export function addCatalogEntry(store: Store, entry: CatalogEntry): Store {
  switch (entry.kind) {
    case "items":
      return { ...store, items: [...store.items, entry.value] };
    case "categories":
      return { ...store, categories: [...store.categories, entry.value] };
    case "locations":
      return { ...store, locations: [...store.locations, entry.value] };
    case "reasons":
      return { ...store, reasons: [...store.reasons, entry.value] };
  }
}

// v1 held the prototype seed with hard-coded balances; it is discarded.
const KEY = `fryto-store-v${DEMO_SEED_VERSION}`;
const LEGACY_KEYS = ["fryto-store-v1"];

function loadStore(): Store {
  if (typeof window === "undefined") return createDemoStore();
  try {
    for (const legacy of LEGACY_KEYS) localStorage.removeItem(legacy);
    const stored = localStorage.getItem(KEY);
    if (!stored) return createDemoStore();
    const parsed = JSON.parse(stored) as Partial<Store>;
    const demo = createDemoStore();
    const receipts = (parsed.receipts ?? demo.receipts).map((receipt) =>
      receipt.imageData
        ? receipt
        : {
            ...receipt,
            imageData: demo.receipts.find((seed) => seed.id === receipt.id)
              ?.imageData,
          },
    );
    return { ...demo, ...parsed, receipts };
  } catch {
    return createDemoStore();
  }
}

function saveStore(store: Store) {
  if (typeof window === "undefined") return;
  try {
    localStorage.setItem(KEY, JSON.stringify(store));
  } catch {}
}

export function useStore() {
  const [store, setStoreState] = useState<Store>(loadStore);

  useEffect(() => {
    if (typeof window !== "undefined") {
      setStoreState(loadStore());
    }
  }, []);

  const update = useCallback((updater: (current: Store) => Store) => {
    setStoreState((current) => {
      const next = updater(current);
      saveStore(next);
      return next;
    });
  }, []);

  const addTransaction = useCallback(
    (transaction: Transaction) => {
      update((current) => {
        const balances = { ...current.balances };
        for (const line of transaction.lines) {
          if (line.from) {
            const key = balanceKey(line.itemId, line.from);
            balances[key] = (balances[key] || 0) - line.quantity;
          }
          if (line.to) {
            const key = balanceKey(line.itemId, line.to);
            balances[key] = (balances[key] || 0) + line.quantity;
          }
        }
        return {
          ...current,
          balances,
          transactions: [transaction, ...current.transactions],
        };
      });

      // Background sync with Go API if reachable
      if (typeof window !== "undefined") {
        const batchInput: MovementBatchInput = {
          request_id: transaction.id || crypto.randomUUID(),
          action: transaction.type,
          entries: transaction.lines.map((l) => ({
            item_id: l.itemId,
            from_location_id: l.from || null,
            to_location_id: l.to || null,
            quantity: l.quantity,
          })),
        };
        opsApi.recordMovementBatch(batchInput).catch(() => {
          // Gracefully handles offline / local fallback mode
        });
      }
    },
    [update],
  );

  const setActualBalance = useCallback(
    (
      userId: string,
      itemId: string,
      locationId: string,
      actual: number,
      reasonId?: string,
    ) => {
      update((current) => {
        const key = balanceKey(itemId, locationId);
        const expected = current.balances[key] || 0;
        const difference = actual - expected;
        const transaction: Transaction = {
          id: crypto.randomUUID(),
          type: "adjust",
          userId,
          createdAt: new Date().toISOString(),
          lines: [
            difference >= 0
              ? { itemId, quantity: difference, to: locationId, reasonId }
              : {
                  itemId,
                  quantity: Math.abs(difference),
                  from: locationId,
                  reasonId,
                },
          ],
        };

        // Background sync with Go API
        if (typeof window !== "undefined") {
          const batchInput: MovementBatchInput = {
            request_id: transaction.id,
            action: "adjust",
            entries: [
              {
                item_id: itemId,
                location_id: locationId,
                physical_count: actual,
              },
            ],
          };
          opsApi.recordMovementBatch(batchInput).catch(() => {});
        }

        return {
          ...current,
          balances: { ...current.balances, [key]: actual },
          transactions: [transaction, ...current.transactions],
        };
      });
    },
    [update],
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
    update,
    addTransaction,
    setActualBalance,
    addReceipt,
    deleteReceipt,
  };
}

export function addReceiptToStore(store: Store, receipt: Receipt): Store {
  return {
    ...store,
    receipts: [receipt, ...(store.receipts || [])],
  };
}

export function deleteReceiptFromStore(store: Store, receiptId: string): Store {
  return {
    ...store,
    receipts: (store.receipts || []).filter((r) => r.id !== receiptId),
  };
}

export function markMessageRead(store: Store, messageId: string): Store {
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

export function updateItem(store: Store, updated: Item): Store {
  return {
    ...store,
    items: store.items.map((item) => (item.id === updated.id ? updated : item)),
  };
}

export function updateCategory(store: Store, updated: NamedEntity): Store {
  return {
    ...store,
    categories: store.categories.map((c) =>
      c.id === updated.id ? updated : c,
    ),
  };
}

export function updateLocation(store: Store, updated: NamedEntity): Store {
  return {
    ...store,
    locations: store.locations.map((l) => (l.id === updated.id ? updated : l)),
  };
}

export function updateReason(store: Store, updated: NamedEntity): Store {
  return {
    ...store,
    reasons: store.reasons.map((r) => (r.id === updated.id ? updated : r)),
  };
}

export function setCatalogEntityActive(
  store: Store,
  kind: CatalogKind,
  id: string,
  active: boolean,
): Store {
  switch (kind) {
    case "items":
      return {
        ...store,
        items: store.items.map((i) => (i.id === id ? { ...i, active } : i)),
      };
    case "categories":
      return {
        ...store,
        categories: store.categories.map((c) =>
          c.id === id ? { ...c, active } : c,
        ),
      };
    case "locations":
      return {
        ...store,
        locations: store.locations.map((l) =>
          l.id === id ? { ...l, active } : l,
        ),
      };
    case "reasons":
      return {
        ...store,
        reasons: store.reasons.map((r) => (r.id === id ? { ...r, active } : r)),
      };
  }
}

export interface DeleteCheckResult {
  allowed: boolean;
  reasonCode?:
    | "has_balance"
    | "has_transactions"
    | "has_linked_items"
    | "has_location_stock"
    | "has_reason_movements";
}

export function canDeleteCatalogEntity(
  store: Store,
  kind: CatalogKind,
  id: string,
): DeleteCheckResult {
  if (kind === "items") {
    const totalBalance = itemBalance(store, id);
    if (totalBalance > 0) {
      return { allowed: false, reasonCode: "has_balance" };
    }
    const hasTx = store.transactions.some((tx) =>
      tx.lines.some((line) => line.itemId === id),
    );
    if (hasTx) {
      return { allowed: false, reasonCode: "has_transactions" };
    }
    return { allowed: true };
  }

  if (kind === "categories") {
    const hasItems = store.items.some((item) => item.categoryId === id);
    if (hasItems) {
      return { allowed: false, reasonCode: "has_linked_items" };
    }
    return { allowed: true };
  }

  if (kind === "locations") {
    const hasStock = Object.entries(store.balances).some(
      ([key, val]) => key.endsWith(`:${id}`) && val > 0,
    );
    if (hasStock) {
      return { allowed: false, reasonCode: "has_location_stock" };
    }
    const hasTx = store.transactions.some(
      (tx) =>
        tx.locationId === id ||
        tx.lines.some(
          (line) =>
            line.destination === id || line.to === id || line.from === id,
        ),
    );
    if (hasTx) {
      return { allowed: false, reasonCode: "has_location_stock" };
    }
    return { allowed: true };
  }

  if (kind === "reasons") {
    const hasTx = store.transactions.some((tx) =>
      tx.lines.some((line) => line.reason === id || line.reasonId === id),
    );
    if (hasTx) {
      return { allowed: false, reasonCode: "has_reason_movements" };
    }
    return { allowed: true };
  }

  return { allowed: true };
}

export function deleteCatalogEntity(
  store: Store,
  kind: CatalogKind,
  id: string,
): Store {
  const check = canDeleteCatalogEntity(store, kind, id);
  if (!check.allowed) return store;

  switch (kind) {
    case "items": {
      const remainingBalances = Object.fromEntries(
        Object.entries(store.balances).filter(
          ([key]) => !key.startsWith(`${id}:`),
        ),
      );
      return {
        ...store,
        items: store.items.filter((i) => i.id !== id),
        balances: remainingBalances,
      };
    }
    case "categories":
      return {
        ...store,
        categories: store.categories.filter((c) => c.id !== id),
      };
    case "locations": {
      const remainingBalances = Object.fromEntries(
        Object.entries(store.balances).filter(
          ([key]) => !key.endsWith(`:${id}`),
        ),
      );
      return {
        ...store,
        locations: store.locations.filter((l) => l.id !== id),
        balances: remainingBalances,
      };
    }
    case "reasons":
      return { ...store, reasons: store.reasons.filter((r) => r.id !== id) };
  }
}

export function updateUser(
  store: Store,
  userId: string,
  patch: Partial<Pick<User, "role" | "phone" | "active">>,
): Store {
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
