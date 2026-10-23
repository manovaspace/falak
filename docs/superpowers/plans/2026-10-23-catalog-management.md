# Catalog Management (View, Edit, Delete/Deactivate) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Deliver complete lifecycle management (detailed viewing, universal editing, soft deactivation, and safe hard deletion) across all catalog entities (`items`, `locations`, `categories`, `reasons`) in Fryto Ops.

**Architecture:** Extend `lib/store.ts` with typed mutation and referential integrity functions. Generalize `CatalogEntryDialog` to support editing any catalog entity. Introduce a dedicated `CatalogDetailPanel` matching the application's detail-view pattern (`UserDetailPanel` / `ItemDetailPage`), and integrate it into `CatalogPage` with active/inactive status filtering and `useDialog()` confirmations.

**Tech Stack:** Next.js 16 (React 19), TypeScript, Tailwind CSS, Bun test runner, Biome.

## Global Constraints

- Never use raw inline styles or hardcoded hex colors; use semantic CSS tokens (`bg-card`, `border-border`, `text-foreground`).
- Import UI primitives and icons from `@manovaspace/ui` or local wrapper (`apps/web/src/components/ui.tsx`).
- Bilingual consistency: all user-visible text must have both Persian (`fa`) and English (`en`) translations in `apps/web/src/lib/i18n.tsx`.
- Numbers in Persian view must use `formatNumber` / `localizeDigits` with Persian digits (`۰-۹`).
- Hard deletion is strictly forbidden if the entity has ledger transactions or positive inventory balances; soft deactivation (`active: false`) is the primary lifecycle action.

---

### Task 1: Store Mutations, Integrity & Safety Rules

**Files:**
- Modify: `apps/web/src/lib/store.ts`
- Create: `apps/web/src/lib/store.test.ts`

**Interfaces:**
- Consumes: `Store`, `NamedEntity`, `Item`, `CatalogKind`, `CatalogEntry` from `apps/web/src/lib/store.ts`.
- Produces:
  ```typescript
  export function updateCategory(store: Store, updated: NamedEntity): Store;
  export function updateLocation(store: Store, updated: NamedEntity): Store;
  export function updateReason(store: Store, updated: NamedEntity): Store;
  export function setCatalogEntityActive(
    store: Store,
    kind: CatalogKind,
    id: string,
    active: boolean,
  ): Store;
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
  ): DeleteCheckResult;
  export function deleteCatalogEntity(
    store: Store,
    kind: CatalogKind,
    id: string,
  ): Store;
  ```

- [ ] **Step 1: Write the failing tests for store mutations and deletion checks**

Create `apps/web/src/lib/store.test.ts`:
```typescript
import { describe, expect, it } from "bun:test";
import {
  canDeleteCatalogEntity,
  deleteCatalogEntity,
  setCatalogEntityActive,
  updateCategory,
  updateLocation,
  updateReason,
  type Store,
} from "./store";

const createMockStore = (): Store => ({
  users: [],
  categories: [
    { id: "c1", name: { fa: "پروتئین", en: "Protein" }, active: true },
    { id: "c2", name: { fa: "خالی", en: "Empty" }, active: true },
  ],
  locations: [
    { id: "l1", name: { fa: "انبار ۱", en: "Storage 1" }, active: true },
    { id: "l2", name: { fa: "انبار ۲", en: "Storage 2" }, active: true },
  ],
  items: [
    {
      id: "i1",
      name: { fa: "مرغ", en: "Chicken" },
      categoryId: "c1",
      unit: "kg",
      condition: "fridge",
      glyph: "CH",
      color: "sage",
      active: true,
      minStock: 5,
    },
    {
      id: "i2",
      name: { fa: "ادویه", en: "Spice" },
      categoryId: "c1",
      unit: "kg",
      condition: "ambient",
      glyph: "SP",
      color: "gold",
      active: true,
    },
  ],
  balances: {
    "i1:l1": 10,
  },
  transactions: [
    {
      id: "t1",
      type: "receive",
      userId: "u1",
      timestamp: "2026-10-23T10:00:00Z",
      lines: [{ itemId: "i1", quantity: 10, destination: "l1" }],
    },
  ],
  messages: [],
});

describe("Catalog Store Mutations", () => {
  it("updates category, location, and reason", () => {
    const store = createMockStore();
    const updatedCat = updateCategory(store, {
      id: "c1",
      name: { fa: "پروتئین تازه", en: "Fresh Protein" },
      active: true,
    });
    expect(updatedCat.categories.find((c) => c.id === "c1")?.name.en).toBe("Fresh Protein");

    const updatedLoc = updateLocation(store, {
      id: "l1",
      name: { fa: "سردخانه اصلی", en: "Main Cold Room" },
      active: true,
      type: "fridge",
    });
    expect(updatedLoc.locations.find((l) => l.id === "l1")?.type).toBe("fridge");
  });

  it("toggles active status for any catalog entity", () => {
    const store = createMockStore();
    const deactivated = setCatalogEntityActive(store, "items", "i1", false);
    expect(deactivated.items.find((i) => i.id === "i1")?.active).toBe(false);

    const reactivated = setCatalogEntityActive(deactivated, "items", "i1", true);
    expect(reactivated.items.find((i) => i.id === "i1")?.active).toBe(true);
  });

  it("prevents hard-deleting items with stock balances or transactions", () => {
    const store = createMockStore();
    const checkItemWithBalance = canDeleteCatalogEntity(store, "items", "i1");
    expect(checkItemWithBalance.allowed).toBe(false);
    expect(checkItemWithBalance.reasonCode).toBe("has_balance");

    const checkCleanItem = canDeleteCatalogEntity(store, "items", "i2");
    expect(checkCleanItem.allowed).toBe(true);

    const deleted = deleteCatalogEntity(store, "items", "i2");
    expect(deleted.items.find((i) => i.id === "i2")).toBeUndefined();
  });

  it("prevents hard-deleting categories with linked items", () => {
    const store = createMockStore();
    const checkUsedCat = canDeleteCatalogEntity(store, "categories", "c1");
    expect(checkUsedCat.allowed).toBe(false);
    expect(checkUsedCat.reasonCode).toBe("has_linked_items");

    const checkEmptyCat = canDeleteCatalogEntity(store, "categories", "c2");
    expect(checkEmptyCat.allowed).toBe(true);

    const deleted = deleteCatalogEntity(store, "categories", "c2");
    expect(deleted.categories.find((c) => c.id === "c2")).toBeUndefined();
  });

  it("prevents hard-deleting locations with stored stock or transactions", () => {
    const store = createMockStore();
    const checkUsedLoc = canDeleteCatalogEntity(store, "locations", "l1");
    expect(checkUsedLoc.allowed).toBe(false);
    expect(checkUsedLoc.reasonCode).toBe("has_location_stock");

    const checkCleanLoc = canDeleteCatalogEntity(store, "locations", "l2");
    expect(checkCleanLoc.allowed).toBe(true);

    const deleted = deleteCatalogEntity(store, "locations", "l2");
    expect(deleted.locations.find((l) => l.id === "l2")).toBeUndefined();
  });
});
```

- [ ] **Step 2: Run test to verify it fails**

Run: `rtk bun --cwd=clients/fryto/ops test apps/web/src/lib/store.test.ts`  
Expected: FAIL with missing exports (`canDeleteCatalogEntity`, `updateCategory`, etc.).

- [ ] **Step 3: Implement minimal functions in `apps/web/src/lib/store.ts`**

Add the following implementations to `apps/web/src/lib/store.ts`:
```typescript
export function updateCategory(store: Store, updated: NamedEntity): Store {
  return {
    ...store,
    categories: store.categories.map((c) => (c.id === updated.id ? updated : c)),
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
        categories: store.categories.map((c) => (c.id === id ? { ...c, active } : c)),
      };
    case "locations":
      return {
        ...store,
        locations: store.locations.map((l) => (l.id === id ? { ...l, active } : l)),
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
        tx.lines.some((line) => line.destination === id),
    );
    if (hasTx) {
      return { allowed: false, reasonCode: "has_location_stock" };
    }
    return { allowed: true };
  }

  if (kind === "reasons") {
    const hasTx = store.transactions.some((tx) =>
      tx.lines.some((line) => line.reason === id),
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
    case "items":
      return { ...store, items: store.items.filter((i) => i.id !== id) };
    case "categories":
      return { ...store, categories: store.categories.filter((c) => c.id !== id) };
    case "locations":
      return { ...store, locations: store.locations.filter((l) => l.id !== id) };
    case "reasons":
      return { ...store, reasons: store.reasons.filter((r) => r.id !== id) };
  }
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `rtk bun --cwd=clients/fryto/ops test apps/web/src/lib/store.test.ts`  
Expected: PASS (all tests pass).

- [ ] **Step 5: Commit**

```bash
rtk git -C clients/fryto/ops add apps/web/src/lib/store.ts apps/web/src/lib/store.test.ts
rtk git -C clients/fryto/ops commit -m "feat(web): add store mutations and referential safety checks for catalog"
```

---

### Task 2: Bilingual Localization Keys

**Files:**
- Modify: `apps/web/src/lib/i18n.tsx`
- Modify: `apps/web/src/lib/i18n.test.ts`

**Interfaces:**
- Consumes: `useI18n` hook and `messages` dictionary in `apps/web/src/lib/i18n.tsx`.
- Produces: New translation keys for actions, statuses, dialogs, and catalog entity cards in both English and Persian.

- [ ] **Step 1: Write test checking catalog translation keys**

Add test in `apps/web/src/lib/i18n.test.ts`:
```typescript
import { messages } from "./i18n";

describe("Catalog translations", () => {
  it("provides complete action and safety translation keys in Persian and English", () => {
    const requiredKeys = [
      "edit",
      "delete",
      "deactivate",
      "activate",
      "status",
      "inactive",
      "allStatuses",
      "activeOnly",
      "inactiveOnly",
      "deactivateConfirmTitle",
      "deactivateConfirmBody",
      "deleteConfirmTitle",
      "deleteConfirmBody",
      "cannotDeleteTitle",
      "cannotDeleteItemWithTransactions",
      "cannotDeleteCategoryWithItems",
      "cannotDeleteLocationWithStock",
      "cannotDeleteReasonWithMovements",
      "itemsInCategory",
      "storedItems",
      "totalUnits",
      "skuCount",
      "storageCondition",
    ] as const;

    for (const key of requiredKeys) {
      expect(messages.fa[key]).toBeDefined();
      expect(messages.en[key]).toBeDefined();
    }
  });
});
```

- [ ] **Step 2: Run test to verify it fails**

Run: `rtk bun --cwd=clients/fryto/ops test apps/web/src/lib/i18n.test.ts`  
Expected: FAIL due to missing keys in `messages.fa` and `messages.en`.

- [ ] **Step 3: Add catalog translation keys to `apps/web/src/lib/i18n.tsx`**

Add in `messages`:
```typescript
// English
edit: "Edit",
deactivate: "Deactivate",
activate: "Activate",
delete: "Delete",
permanentDelete: "Permanent delete",
status: "Status",
inactive: "Inactive",
allStatuses: "All statuses",
activeOnly: "Active only",
inactiveOnly: "Inactive only",
deactivateConfirmTitle: "Deactivate entity",
deactivateConfirmBody: "Are you sure you want to deactivate this entry? It will be hidden from new operations.",
deleteConfirmTitle: "Permanently delete",
deleteConfirmBody: "Are you sure you want to permanently delete this entry? This action cannot be undone.",
cannotDeleteTitle: "Cannot delete",
cannotDeleteItemWithTransactions: "This item has existing stock or movement records. Deactivate it instead to keep ledger history intact.",
cannotDeleteCategoryWithItems: "This category has items assigned to it. Reassign or remove items before deleting.",
cannotDeleteLocationWithStock: "This location contains stored inventory. Transfer all stock before deleting.",
cannotDeleteReasonWithMovements: "This reason is referenced in past transactions and cannot be deleted.",
itemsInCategory: "Items in category",
storedItems: "Stored items in location",
totalUnits: "Total units",
skuCount: "SKU count",
storageCondition: "Storage condition",

// Persian
edit: "ویرایش",
deactivate: "غیرفعال‌سازی",
activate: "فعال‌سازی",
delete: "حذف",
permanentDelete: "حذف دائمی",
status: "وضعیت",
inactive: "غیرفعال",
allStatuses: "همه وضعیت‌ها",
activeOnly: "فقط فعال‌ها",
inactiveOnly: "فقط غیرفعال‌ها",
deactivateConfirmTitle: "غیرفعال‌سازی مورد",
deactivateConfirmBody: "آیا از غیرفعال‌سازی این مورد اطمینان دارید؟ از ثبت عملیات‌های جدید مخفی خواهد شد.",
deleteConfirmTitle: "حذف دائمی",
deleteConfirmBody: "آیا از حذف دائمی این مورد اطمینان دارید؟ این عملیات غیرقابل بازگشت است.",
cannotDeleteTitle: "امکان حذف وجود ندارد",
cannotDeleteItemWithTransactions: "این کالا دارای موجودی یا سابقه گردش است. برای حفظ اسناد حسابداری، آن را غیرفعال کنید.",
cannotDeleteCategoryWithItems: "این دسته‌بندی دارای کالاهای وابسته است. ابتدا کالاها را منتقل یا حذف کنید.",
cannotDeleteLocationWithStock: "این انبار دارای موجودی کالا است. پیش از حذف، موجودی آن را منتقل کنید.",
cannotDeleteReasonWithMovements: "این دلیل در تراکنش‌های پیشین ثبت شده و برای حفظ تاریخچه قابل حذف نیست.",
itemsInCategory: "کالاهای این دسته",
storedItems: "کالاهای موجود در این انبار",
totalUnits: "مجموع واحدها",
skuCount: "تعداد اقلام",
storageCondition: "شرایط نگهداری",
```

- [ ] **Step 4: Run test to verify it passes**

Run: `rtk bun --cwd=clients/fryto/ops test apps/web/src/lib/i18n.test.ts`  
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
rtk git -C clients/fryto/ops add apps/web/src/lib/i18n.tsx apps/web/src/lib/i18n.test.ts
rtk git -C clients/fryto/ops commit -m "feat(i18n): add catalog management and safety messages in fa and en"
```

---

### Task 3: Universal Edit Modal (`CatalogEntryDialog`)

**Files:**
- Modify: `apps/web/src/components/CatalogEntryDialog.tsx`

**Interfaces:**
- Consumes: `CatalogKind`, `Store`, `Item`, `NamedEntity`, `CatalogEntry` from `../lib/store`.
- Produces: `CatalogEntryDialog` with `initialValue?: Item | NamedEntity` support for editing any entity.

- [ ] **Step 1: Update `CatalogEntryDialogProps` and form initial state**

Update props in `CatalogEntryDialog.tsx`:
```typescript
export default function CatalogEntryDialog({
  kind,
  store,
  item,
  initialValue,
  onSave,
  onClose,
}: {
  kind: CatalogKind;
  store: Store;
  // Backward compatibility alias: 'item' or generic 'initialValue'
  item?: Item;
  initialValue?: Item | NamedEntity;
  onSave: (entry: CatalogEntry) => void;
  onClose: () => void;
})
```

Resolve target entity:
```typescript
const targetEntity = (initialValue || item) as Item | NamedEntity | undefined;
const isEditing = targetEntity !== undefined;
const targetItem = kind === "items" && isEditing ? (targetEntity as Item) : undefined;
```

Initialize fields from `targetEntity`:
- `nameFa`: `targetEntity?.name.fa ?? ""`
- `nameEn`: `targetEntity?.name.en ?? ""`
- `locationCondition`: `(targetEntity?.type as "ambient" | "fridge" | "freezer") ?? "ambient"` (for locations)
- `reasonType`: `(targetEntity?.type as typeof reasonTypes[number]) ?? "waste"` (for reasons)
- `requiresDescription`: `Boolean(targetEntity?.isOther)` (for reasons)
- Items fields: `targetItem?.categoryId`, `targetItem?.unit`, `targetItem?.condition`, `targetItem?.color`, `targetItem?.minStock`.

- [ ] **Step 2: Add Location condition selector and update submit handler**

In the form render, when `kind === "locations"`, render a condition selector:
```tsx
{kind === "locations" && (
  <SelectField
    label={t("storageCondition")}
    value={locationCondition}
    onChange={(e) => setLocationCondition(e.target.value as "ambient" | "fridge" | "freezer")}
  >
    <option value="ambient">{t("ambient")}</option>
    <option value="fridge">{t("fridge")}</option>
    <option value="freezer">{t("freezer")}</option>
  </SelectField>
)}
```

In `submit(event)`:
- If editing: preserve existing `id` and `active` (`targetEntity.id`, `targetEntity.active ?? true`).
- If creating: generate `crypto.randomUUID()` and set `active: true`.
- For `locations`: save `{ id, name, type: locationCondition, active }`.
- For `reasons`: save `{ id, name, type: reasonType, isOther: requiresDescription, active }`.
- For `categories`: save `{ id, name, active }`.
- For `items`: update item fields and invoke `onSave({ kind: "items", value: ... })`.

- [ ] **Step 3: Verify with TypeScript build**

Run: `rtk bun --cwd=clients/fryto/ops run typecheck`  
Expected: PASS.

- [ ] **Step 4: Commit**

```bash
rtk git -C clients/fryto/ops add apps/web/src/components/CatalogEntryDialog.tsx
rtk git -C clients/fryto/ops commit -m "feat(web): generalize CatalogEntryDialog for universal entity editing"
```

---

### Task 4: Catalog Detail Inspector (`CatalogDetailPanel`)

**Files:**
- Create: `apps/web/src/components/CatalogDetailPanel.tsx`

**Interfaces:**
- Consumes:
  - `Store`, `CatalogKind`, `Item`, `NamedEntity`, `setCatalogEntityActive`, `deleteCatalogEntity`, `canDeleteCatalogEntity` from `../lib/store`.
  - `useDialog` from `./Dialog`.
  - `useI18n` from `../lib/i18n`.
- Produces: `CatalogDetailPanel` component for inspecting items, locations, categories, and reasons.

- [ ] **Step 1: Create `CatalogDetailPanel.tsx` with header, actions, and safety dialogs**

Implement `apps/web/src/components/CatalogDetailPanel.tsx`:
```tsx
"use client";

import { useDialog } from "./Dialog";
import Icon from "./Icon";
import { Badge, Button, IconButton, PageTitle } from "./ui";
import { useI18n, type Locale } from "../lib/i18n";
import {
  canDeleteCatalogEntity,
  deleteCatalogEntity,
  itemBalance,
  setCatalogEntityActive,
  type CatalogKind,
  type Item,
  type NamedEntity,
  type Store,
} from "../lib/store";

function localized(entity: { name: Record<Locale, string> }, locale: Locale) {
  return entity.name[locale];
}

export default function CatalogDetailPanel({
  kind,
  id,
  store,
  update,
  onBack,
  onEdit,
}: {
  kind: CatalogKind;
  id: string;
  store: Store;
  update: (updater: (store: Store) => Store) => void;
  onBack: () => void;
  onEdit: () => void;
}) {
  const { locale, t, localizeDigits } = useI18n();
  const { confirm } = useDialog();

  const entity =
    kind === "items"
      ? store.items.find((i) => i.id === id)
      : (store[kind] as NamedEntity[]).find((e) => e.id === id);

  if (!entity) return null;

  const isActive = entity.active !== false;
  const deleteCheck = canDeleteCatalogEntity(store, kind, id);

  const handleToggleActive = async () => {
    if (isActive) {
      const ok = await confirm({
        title: t("deactivateConfirmTitle"),
        body: t("deactivateConfirmBody"),
        confirmLabel: t("deactivate"),
        tone: "warning",
      });
      if (!ok) return;
    }
    update((current) => setCatalogEntityActive(current, kind, id, !isActive));
  };

  const handleDelete = async () => {
    if (!deleteCheck.allowed) {
      const reasonKey =
        deleteCheck.reasonCode === "has_balance" ||
        deleteCheck.reasonCode === "has_transactions"
          ? "cannotDeleteItemWithTransactions"
          : deleteCheck.reasonCode === "has_linked_items"
            ? "cannotDeleteCategoryWithItems"
            : deleteCheck.reasonCode === "has_location_stock"
              ? "cannotDeleteLocationWithStock"
              : "cannotDeleteReasonWithMovements";

      await confirm({
        title: t("cannotDeleteTitle"),
        body: t(reasonKey),
        confirmLabel: t("close"),
        cancelLabel: "",
        tone: "warning",
      });
      return;
    }

    const ok = await confirm({
      title: t("deleteConfirmTitle"),
      body: t("deleteConfirmBody"),
      confirmLabel: t("delete"),
      tone: "danger",
    });
    if (!ok) return;

    update((current) => deleteCatalogEntity(current, kind, id));
    onBack();
  };

  return (
    <div className="page catalog-detail">
      <div className="catalog-detail__header">
        <IconButton icon="back" label={t("back")} onClick={onBack} />
        <div className="catalog-detail__title-wrap">
          <h2>{localized(entity, locale)}</h2>
          <div className="catalog-detail__tags">
            <Badge tone={isActive ? "success" : "neutral"}>
              {isActive ? t("active") : t("inactive")}
            </Badge>
            <span className="catalog-detail__subtext">{t(kind)}</span>
          </div>
        </div>
      </div>

      <div className="catalog-detail__action-bar">
        <Button variant="secondary" onClick={onEdit}>
          {t("edit")}
        </Button>
        <Button variant="secondary" onClick={handleToggleActive}>
          {isActive ? t("deactivate") : t("activate")}
        </Button>
        <Button
          variant="danger"
          onClick={handleDelete}
          disabled={!deleteCheck.allowed}
          title={!deleteCheck.allowed ? t("cannotDeleteTitle") : undefined}
        >
          {t("delete")}
        </Button>
      </div>

      <div className="catalog-detail__body">
        {kind === "items" && (
          <ItemDetailCards item={entity as Item} store={store} locale={locale} />
        )}
        {kind === "locations" && (
          <LocationDetailCards location={entity as NamedEntity} store={store} locale={locale} />
        )}
        {kind === "categories" && (
          <CategoryDetailCards category={entity as NamedEntity} store={store} locale={locale} />
        )}
        {kind === "reasons" && (
          <ReasonDetailCards reason={entity as NamedEntity} store={store} locale={locale} />
        )}
      </div>
    </div>
  );
}

function ItemDetailCards({ item, store, locale }: { item: Item; store: Store; locale: Locale }) {
  const { t } = useI18n();
  const category = store.categories.find((c) => c.id === item.categoryId);
  const total = itemBalance(store, item.id);

  return (
    <div className="detail-cards">
      <section className="section-block">
        <div className="section-heading"><h3>{t("specifications")}</h3></div>
        <div className="detail-grid">
          <div><dt>{t("category")}</dt><dd>{category ? localized(category, locale) : "—"}</dd></div>
          <div><dt>{t("unit")}</dt><dd>{t(item.unit)}</dd></div>
          <div><dt>{t("storageCondition")}</dt><dd>{t(item.condition)}</dd></div>
          <div><dt>{t("totalStock")}</dt><dd>{total} {t(item.unit)}</dd></div>
        </div>
      </section>

      <section className="section-block">
        <div className="section-heading"><h3>{t("stockByLocation")}</h3></div>
        <div className="management-list">
          {store.locations.map((loc) => {
            const bal = store.balances[`${item.id}:${loc.id}`] || 0;
            return (
              <div key={loc.id} className="management-row">
                <span><strong>{localized(loc, locale)}</strong></span>
                <Badge tone={bal > 0 ? "default" : "neutral"}>{bal} {t(item.unit)}</Badge>
              </div>
            );
          })}
        </div>
      </section>
    </div>
  );
}

function LocationDetailCards({ location, store, locale }: { location: NamedEntity; store: Store; locale: Locale }) {
  const { t } = useI18n();
  const storedItems = store.items.filter(
    (item) => (store.balances[`${item.id}:${location.id}`] || 0) > 0,
  );

  return (
    <div className="detail-cards">
      <section className="section-block">
        <div className="section-heading"><h3>{t("specifications")}</h3></div>
        <div className="detail-grid">
          <div><dt>{t("storageCondition")}</dt><dd>{location.type ? t(location.type) : t("ambient")}</dd></div>
          <div><dt>{t("skuCount")}</dt><dd>{storedItems.length}</dd></div>
        </div>
      </section>

      <section className="section-block">
        <div className="section-heading"><h3>{t("storedItems")}</h3></div>
        <div className="management-list">
          {storedItems.length === 0 && <p className="field-hint">{t("empty")}</p>}
          {storedItems.map((item) => {
            const bal = store.balances[`${item.id}:${location.id}`] || 0;
            return (
              <div key={item.id} className="management-row">
                <span><strong>{localized(item, locale)}</strong></span>
                <Badge tone="default">{bal} {t(item.unit)}</Badge>
              </div>
            );
          })}
        </div>
      </section>
    </div>
  );
}

function CategoryDetailCards({ category, store, locale }: { category: NamedEntity; store: Store; locale: Locale }) {
  const { t } = useI18n();
  const linkedItems = store.items.filter((item) => item.categoryId === category.id);

  return (
    <div className="detail-cards">
      <section className="section-block">
        <div className="section-heading"><h3>{t("itemsInCategory")} ({linkedItems.length})</h3></div>
        <div className="management-list">
          {linkedItems.length === 0 && <p className="field-hint">{t("empty")}</p>}
          {linkedItems.map((item) => (
            <div key={item.id} className="management-row">
              <span><strong>{localized(item, locale)}</strong></span>
              <Badge tone={item.active !== false ? "success" : "neutral"}>
                {item.active !== false ? t("active") : t("inactive")}
              </Badge>
            </div>
          ))}
        </div>
      </section>
    </div>
  );
}

function ReasonDetailCards({ reason, store, locale }: { reason: NamedEntity; store: Store; locale: Locale }) {
  const { t } = useI18n();
  const usageCount = store.transactions.reduce(
    (count, tx) => count + tx.lines.filter((l) => l.reason === reason.id).length,
    0,
  );

  return (
    <div className="detail-cards">
      <section className="section-block">
        <div className="section-heading"><h3>{t("specifications")}</h3></div>
        <div className="detail-grid">
          <div><dt>{t("reasonType")}</dt><dd>{reason.type ? t(reason.type) : "—"}</dd></div>
          <div><dt>{t("requiresDescription")}</dt><dd>{reason.isOther ? t("yes") : t("no")}</dd></div>
          <div><dt>{t("usageCount")}</dt><dd>{usageCount}</dd></div>
        </div>
      </section>
    </div>
  );
}
```

- [ ] **Step 2: Add CSS layout styling in `apps/web/src/app/globals.css`**

Add CSS rules for `.catalog-detail` and `.catalog-detail__action-bar`:
```css
.catalog-detail__header {
  display: flex;
  align-items: center;
  gap: 1rem;
  margin-bottom: 1.5rem;
}

.catalog-detail__title-wrap h2 {
  margin: 0;
  font-size: 1.25rem;
  font-weight: 700;
}

.catalog-detail__tags {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  margin-top: 0.25rem;
}

.catalog-detail__subtext {
  font-size: 0.8125rem;
  color: var(--color-muted-foreground);
}

.catalog-detail__action-bar {
  display: flex;
  gap: 0.75rem;
  margin-bottom: 1.5rem;
}

.detail-cards {
  display: flex;
  flex-direction: column;
  gap: 1.5rem;
}

.detail-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(130px, 1fr));
  gap: 1rem;
  padding: 1rem;
  background: var(--color-card);
  border: 1px solid var(--color-border);
  border-radius: 0.75rem;
}

.detail-grid dt {
  font-size: 0.75rem;
  color: var(--color-muted-foreground);
  margin-bottom: 0.25rem;
}

.detail-grid dd {
  font-size: 0.9375rem;
  font-weight: 600;
  margin: 0;
}
```

- [ ] **Step 3: Verify TypeScript compiles without error**

Run: `rtk bun --cwd=clients/fryto/ops run typecheck`  
Expected: PASS.

- [ ] **Step 4: Commit**

```bash
rtk git -C clients/fryto/ops add apps/web/src/components/CatalogDetailPanel.tsx apps/web/src/app/globals.css
rtk git -C clients/fryto/ops commit -m "feat(web): add CatalogDetailPanel with inspection cards and safe actions"
```

---

### Task 5: Catalog Page Integration & Filtering

**Files:**
- Modify: `apps/web/src/app/page.tsx`

**Interfaces:**
- Consumes:
  - `CatalogDetailPanel` from `../components/CatalogDetailPanel`.
  - `CatalogEntryDialog` from `../components/CatalogEntryDialog`.
  - `updateCategory`, `updateLocation`, `updateReason`, `updateItem` from `../lib/store`.
- Produces: Integrated `CatalogPage` supporting detail inspection, status filtering, and universal editing.

- [ ] **Step 1: Update `CatalogPage` state and handlers in `apps/web/src/app/page.tsx`**

In `CatalogPage` (`apps/web/src/app/page.tsx`):
1. Add state:
   ```typescript
   const [statusFilter, setStatusFilter] = useState<"all" | "active" | "inactive">("active");
   const [selectedEntityId, setSelectedEntityId] = useState<string | null>(null);
   const [editingEntry, setEditingEntry] = useState<{
     kind: CatalogKind;
     value: Item | NamedEntity;
   } | null>(null);
   ```

2. Filter items and entries by query and status:
   ```typescript
   const matchesStatus = (entity: { active?: boolean }) => {
     if (statusFilter === "all") return true;
     const isActive = entity.active !== false;
     return statusFilter === "active" ? isActive : !isActive;
   };

   const visibleItems = store.items.filter(
     (item) => matchesCatalogQuery(item) && matchesStatus(item),
   );
   const catalogEntries: NamedEntity[] =
     catalog === "items" ? [] : store[catalog];
   const visibleEntries = catalogEntries.filter(
     (entry) => matchesCatalogQuery(entry) && matchesStatus(entry),
   );
   ```

3. Render status filter pills below kind pills:
   ```tsx
   <div className="filter-row filter-row--secondary">
     {(["active", "inactive", "all"] as const).map((filter) => (
       <button
         type="button"
         key={filter}
         className={statusFilter === filter ? "filter-pill is-active" : "filter-pill"}
         onClick={() => setStatusFilter(filter)}
       >
         {t(filter === "all" ? "allStatuses" : filter === "active" ? "activeOnly" : "inactiveOnly")}
       </button>
     ))}
   </div>
   ```

4. If `selectedEntityId` is present:
   ```tsx
   if (selectedEntityId) {
     return (
       <CatalogDetailPanel
         kind={catalog}
         id={selectedEntityId}
         store={store}
         update={update}
         onBack={() => setSelectedEntityId(null)}
         onEdit={() => {
           const entity =
             catalog === "items"
               ? store.items.find((i) => i.id === selectedEntityId)
               : (store[catalog] as NamedEntity[]).find((e) => e.id === selectedEntityId);
           if (entity) setEditingEntry({ kind: catalog, value: entity });
         }}
       />
     );
   }
   ```

5. Make rows for non-items clickable:
   ```tsx
   {catalog !== "items" &&
     visibleEntries.map((entry) => (
       <button
         type="button"
         key={entry.id}
         className="management-row management-row--action"
         onClick={() => setSelectedEntityId(entry.id)}
       >
         <span className="list-dot" />
         <span>
           <strong>{localized(entry, locale)}</strong>
           {entry.type && <small>{t(entry.type)}</small>}
         </span>
         <Badge tone={entry.active !== false ? "success" : "neutral"}>
           {entry.active !== false ? t("active") : t("inactive")}
         </Badge>
         <Icon name="chevron" />
       </button>
     ))}
   ```

6. Render universal edit dialog when `editingEntry` is non-null:
   ```tsx
   {editingEntry && (
     <CatalogEntryDialog
       kind={editingEntry.kind}
       store={store}
       initialValue={editingEntry.value}
       onClose={() => setEditingEntry(null)}
       onSave={(entry) => {
         if (entry.kind === "items") {
           update((current) => updateItem(current, entry.value));
         } else if (entry.kind === "categories") {
           update((current) => updateCategory(current, entry.value));
         } else if (entry.kind === "locations") {
           update((current) => updateLocation(current, entry.value));
         } else if (entry.kind === "reasons") {
           update((current) => updateReason(current, entry.value));
         }
         setEditingEntry(null);
       }}
     />
   )}
   ```

- [ ] **Step 2: Run typecheck and tests**

Run:
```bash
rtk bun --cwd=clients/fryto/ops run typecheck
rtk bun --cwd=clients/fryto/ops test
```
Expected: PASS.

- [ ] **Step 3: Commit**

```bash
rtk git -C clients/fryto/ops add apps/web/src/app/page.tsx
rtk git -C clients/fryto/ops commit -m "feat(web): integrate detail view, status filtering, and edit actions into CatalogPage"
```

---

### Task 6: Full Verification Suite

**Files:**
- Test all components and builds across workspace

- [ ] **Step 1: Run comprehensive tests**

```bash
rtk bun --cwd=clients/fryto/ops test
rtk bun --cwd=clients/fryto/ops run selfcheck
```
Expected: All tests pass.

- [ ] **Step 2: Run linter and formatting check**

```bash
rtk bun --cwd=clients/fryto/ops run lint
```
Expected: Zero lint errors.

- [ ] **Step 3: Run full typecheck**

```bash
rtk bun --cwd=clients/fryto/ops run typecheck
```
Expected: Zero type errors across all packages.
