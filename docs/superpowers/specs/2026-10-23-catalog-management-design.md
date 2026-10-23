# Catalog Management (View, Edit, Delete/Deactivate) Design

**Status:** Approved  
**Date:** 2026-10-23  
**Scope:** Provide comprehensive lifecycle management (detailed viewing, universal editing, soft deactivation, and safe hard deletion) across all catalog entities (`items`, `locations`, `categories`, `reasons`) in Fryto Ops web app.

---

## 1. Problem Statement & Existing Gaps

In Fryto Ops (`clients/fryto/ops`), catalog management was severely incomplete:
1. **View Gap:** Clicking an item immediately opened an editing modal without any read-only inspection (stock across locations, minimum threshold status, recent ledger movements). Categories, locations, and reasons rendered as inert, static rows (`ManagementRow`) with no inspection capabilities.
2. **Edit Gap:** Only items could be edited via `CatalogEntryDialog`. Categories, locations, and reasons were create-only, with no UI or store mutations to modify existing entries.
3. **Delete & Deactivate Gap:** There was zero deletion or deactivation functionality in the UI and state. No toggle existed for `active: boolean` despite the data model supporting it, and no deletion functions existed in `lib/store.ts`.
4. **Data Integrity & Audit Safety Risk:** In a restaurant inventory system, hard-deleting items, locations, or reasons with active balances or historical transactions (`store.transactions`) corrupts ledger history. A clear separation between safe soft-deactivation (primary) and hard deletion (restricted to unused entities) was absent.
5. **Archive / Inactive Visibility:** No status filter (`active` / `inactive` / `all`) existed; deactivated entities could not be viewed or reactivated.

---

## 2. Architectural Design & Interaction Model

We adopt **Approach 1: Unified Detail View + Action Controls**, fully consistent with existing Fryto Ops navigation patterns (`UserDetailPanel` in Team and `ItemDetailPage` in Inventory).

### Navigation Flow
```
CatalogPage
  ├── Filter Toolbar (Kind: items | locations | categories | reasons; Status: active | inactive | all)
  ├── Search Field
  ├── Management List (Interactive rows with chevron and status badge)
  │     └── Click Row ───► Opens CatalogDetailPanel (Back button returns to list)
  │
  ├── CatalogDetailPanel
  │     ├── Header & Identity (Avatar/glyph, Name FA/EN, Status Badge)
  │     ├── Action Bar (Edit button, Deactivate/Reactivate button, Delete button)
  │     ├── Entity Insights (Stock distribution, linked items, condition, movements)
  │     │
  │     ├── Click Edit ───► Opens Universal CatalogEntryDialog (pre-populated)
  │     ├── Click Deactivate ───► useDialog confirmation ──► soft deactivates
  │     └── Click Delete ──► Check canDeleteCatalogEntity ──► hard delete or blocked alert
  │
  └── "+ Add" Toolbar Button ───► Opens Universal CatalogEntryDialog (blank create)
```

---

## 3. Data Model & State Mutations (`apps/web/src/lib/store.ts`)

### Store Functions
We add complete mutation and validation functions to `lib/store.ts`:

```typescript
// 1. Entity Mutations
export function updateCategory(store: Store, updated: NamedEntity): Store;
export function updateLocation(store: Store, updated: NamedEntity): Store;
export function updateReason(store: Store, updated: NamedEntity): Store;

// 2. Lifecycle Status Toggle (Soft Deactivation / Reactivation)
export function setCatalogEntityActive(
  store: Store,
  kind: CatalogKind,
  id: string,
  active: boolean,
): Store;

// 3. Referential Safety Check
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

// 4. Hard Deletion (failsafe guarded)
export function deleteCatalogEntity(
  store: Store,
  kind: CatalogKind,
  id: string,
): Store;
```

### Safety Rules Matrix

| Entity | Hard Delete Condition (`allowed: true`) | Block Reason & Guidance |
| :--- | :--- | :--- |
| **Item** | Total balance across all locations is 0 (`itemBalance(store, id) === 0`) AND zero ledger transactions reference `itemId === id`. | Blocked if balance > 0 or has transaction history. Guide user to **Deactivate** instead to preserve audit logs. |
| **Location** | Zero stock stored in this location (`sum(balances[*:id]) === 0`) AND no movement records destination/origin is this location. | Blocked if location holds stock or transactions. Guide user to transfer stock before deleting or deactivate. |
| **Category** | No items assigned to this category (`store.items.every(i => i.categoryId !== id)`). | Blocked if items still assigned. Guide user to reassign items first. |
| **Reason** | No transaction lines reference this reason ID. | Blocked if referenced in transactions. Guide user to deactivate. |

---

## 4. UI Components Specification

### 4.1 `CatalogDetailPanel` (`apps/web/src/components/CatalogDetailPanel.tsx` or in `page.tsx`)
Rendered when an entity is selected in `CatalogPage`:
- **Props:**
  ```typescript
  interface CatalogDetailPanelProps {
    kind: CatalogKind;
    id: string;
    store: Store;
    update: (updater: (store: Store) => Store) => void;
    onBack: () => void;
    onEdit: () => void;
  }
  ```
- **Header:**
  - `IconButton icon="back"` to return.
  - Bilingual title (`name[locale]`) and subtitle (kind + status).
  - `<Badge tone={active ? "success" : "neutral"}>`.
- **Action Toolbar:**
  - **Edit:** Primary/secondary button, triggers `onEdit()`.
  - **Deactivate / Reactivate:** Toggles `active` state using `useDialog()` confirmation.
  - **Delete:** Button styled with danger variant. Disabled if `!canDelete.allowed` with tooltip/reason, or triggers delete modal if allowed.
- **Entity Specific Cards:**
  - **Items:** Avatar glyph/swatch, Category name, Unit, Storage Condition, Min-Stock, Stock by Location table, and Recent Movements list.
  - **Locations:** Storage capability badge (Ambient / Fridge / Freezer), Total unique SKUs stored, Total physical count, and list of items currently housed.
  - **Categories:** Total item count (active vs inactive), list of assigned items with their current stock.
  - **Reasons:** Reason type (`waste` / `consume`), Description required tag (`isOther`), and number of historical usages.

### 4.2 `CatalogEntryDialog` Extensions (`apps/web/src/components/CatalogEntryDialog.tsx`)
Upgraded to support editing any existing entity:
- **Props Update:**
  ```typescript
  export default function CatalogEntryDialog({
    kind,
    store,
    initialValue,
    onSave,
    onClose,
  }: {
    kind: CatalogKind;
    store: Store;
    initialValue?: Item | NamedEntity;
    onSave: (entry: CatalogEntry) => void;
    onClose: () => void;
  });
  ```
- **Form State Initialization:**
  - Initializes `nameFa` and `nameEn` from `initialValue?.name`.
  - For items: populates `categoryId`, `unit`, `condition`, `color`, `minStock`.
  - For locations: populates `name` and allows selecting storage condition (`ambient`, `fridge`, `freezer`) stored in `type`.
  - For categories: populates `name`.
  - For reasons: populates `reasonType` and `requiresDescription`.
- **Submission:**
  - Updates existing entry with existing `id` and preserved `active` state.
  - Dispatches `onSave(entry)` which invokes `updateItem`, `updateLocation`, `updateCategory`, or `updateReason`.

### 4.3 `CatalogPage` List & Status Filtering (`apps/web/src/app/page.tsx`)
- **Row Interactivity:** All entries render as clickable `button.management-row.management-row--action` with chevron indicator.
- **Status Filter:** Filter pills for `Active`, `Inactive`, and `All`.
  - Defaults to `Active` (or `All` with clear badges) to avoid accidental selection of archived records.
- **Detail View Toggle:** When an entity row is clicked, sets `selectedEntityId` to show `CatalogDetailPanel`.

---

## 5. Bilingual Localization (`apps/web/src/lib/i18n.tsx`)

Translations added to both `en` and `fa` dictionaries:

```typescript
// Action labels
edit: { en: "Edit", fa: "ویرایش" },
deactivate: { en: "Deactivate", fa: "غیرفعال‌سازی" },
activate: { en: "Activate", fa: "فعال‌سازی" },
delete: { en: "Delete", fa: "حذف" },
permanentDelete: { en: "Permanent delete", fa: "حذف دائمی" },

// Statuses & filters
status: { en: "Status", fa: "وضعیت" },
inactive: { en: "Inactive", fa: "غیرفعال" },
allStatuses: { en: "All statuses", fa: "همه وضعیت‌ها" },
activeOnly: { en: "Active only", fa: "فقط فعال‌ها" },
inactiveOnly: { en: "Inactive only", fa: "فقط غیرفعال‌ها" },

// Dialogs & safety notices
deactivateConfirmTitle: { en: "Deactivate entity", fa: "غیرفعال‌سازی مورد" },
deactivateConfirmBody: { 
  en: "Are you sure you want to deactivate this entry? It will be hidden from new operations.", 
  fa: "آیا از غیرفعال‌سازی این مورد اطمینان دارید؟ از ثبت عملیات‌های جدید مخفی خواهد شد." 
},
deleteConfirmTitle: { en: "Permanently delete", fa: "حذف دائمی" },
deleteConfirmBody: { 
  en: "Are you sure you want to permanently delete this entry? This cannot be undone.", 
  fa: "آیا از حذف دائمی این مورد اطمینان دارید؟ این عملیات غیرقابل بازگشت است." 
},
cannotDeleteTitle: { en: "Cannot delete", fa: "امکان حذف وجود ندارد" },
cannotDeleteItemWithTransactions: { 
  en: "This item has existing stock or movement records. Deactivate it instead to keep ledger history intact.", 
  fa: "این کالا دارای موجودی یا سابقه گردش است. برای حفظ اسناد حسابداری، آن را غیرفعال کنید." 
},
cannotDeleteCategoryWithItems: { 
  en: "This category has items assigned to it. Reassign or remove items before deleting.", 
  fa: "این دسته‌بندی دارای کالاهای وابسته است. ابتدا کالاها را منتقل یا حذف کنید." 
},
cannotDeleteLocationWithStock: { 
  en: "This location contains stored inventory. Transfer all stock before deleting.", 
  fa: "این انبار دارای موجودی کالا است. پیش از حذف، موجودی آن را منتقل کنید." 
},
cannotDeleteReasonWithMovements: { 
  en: "This reason is referenced in past transactions and cannot be deleted.", 
  fa: "این دلیل در تراکنش‌های پیشین ثبت شده و برای حفظ تاریخچه قابل حذف نیست." 
},

// Inspector details
itemsInCategory: { en: "Items in category", fa: "کالاهای این دسته" },
storedItems: { en: "Stored items", fa: "کالاهای موجود در این انبار" },
totalUnits: { en: "Total units", fa: "مجموع واحدها" },
skuCount: { en: "SKU count", fa: "تعداد اقلام" },
storageCondition: { en: "Storage condition", fa: "شرایط نگهداری" }
```

---

## 6. Verification & Quality Gates

1. **Type Checking:** `bun run typecheck` across all workspace packages and apps.
2. **Linting:** `bun run lint` (Biome rules check).
3. **Core Domain & API Client Asserts:** `bun run selfcheck`.
4. **Automated Unit Tests:**
   - Store mutation tests: `updateCategory`, `updateLocation`, `updateReason`, `setCatalogEntityActive`.
   - Referential integrity assertion tests:
     - Deleting item with balance > 0 fails with `has_balance`.
     - Deleting item with transactions fails with `has_transactions`.
     - Deleting category with items fails with `has_linked_items`.
     - Deleting clean/unused item, category, location, or reason succeeds.
   - Component rendering & user interaction verification.
