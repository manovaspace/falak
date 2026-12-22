import { balanceKey } from "@falak/core";
import type {
  Item as ApiItem,
  Location as ApiLocation,
  Category,
  CategoryInput,
  InventoryBalance,
  ItemInput,
  LocationInput,
  MovementOperator,
  Reason,
  StockMovement,
} from "@falak/core/api/generated";
import { displayName } from "../../../lib/display-name";
import type {
  ActionType,
  InventoryTransaction,
  Item,
  MovementLine,
  NamedEntity,
  User,
} from "../../../lib/store";

/** Waste reasons are a fixed server-side list; the API rejects anything else. */
const WASTE_REASON_CODES = [
  "spoiled",
  "damaged",
  "prep_error",
  "other",
] as const;

type WasteReasonCode = (typeof WASTE_REASON_CODES)[number];

const WASTE_REASON_NAMES: Record<WasteReasonCode, { fa: string; en: string }> =
  {
    spoiled: { fa: "فاسد شده", en: "Spoiled" },
    damaged: { fa: "آسیب دیده", en: "Damaged" },
    prep_error: { fa: "خطای آماده‌سازی", en: "Prep error" },
    other: { fa: "سایر", en: "Other" },
  };

export function wasteReasons(): NamedEntity[] {
  return WASTE_REASON_CODES.map((code) => ({
    id: code,
    name: WASTE_REASON_NAMES[code],
    active: true,
    type: "waste",
    isOther: code === "other",
  }));
}

export function reasonToUi(reason: Reason): NamedEntity {
  const known = reason.slug
    ? WASTE_REASON_NAMES[reason.slug as WasteReasonCode]
    : undefined;
  return {
    id: reason.slug || reason.id,
    name: { fa: reason.name_fa, en: known?.en ?? reason.name_fa },
    active: reason.is_active,
    type: reason.type,
    isOther: reason.is_other,
  };
}

const COLORS: readonly Item["color"][] = [
  "sage",
  "gold",
  "sand",
  "blue",
  "rose",
  "clay",
];

const API_UNIT_TO_UI: Record<string, Item["unit"]> = {
  kg: "kg",
  l: "liter",
  each: "each",
  pack: "pack",
};

const UI_UNIT_TO_API: Record<Item["unit"], ItemInput["unit"]> = {
  kg: "kg",
  liter: "l",
  each: "each",
  pack: "pack",
};

type Condition = Item["condition"];

export function conditionFromRequirement(
  requirement: ItemInput["storage_requirement"],
): Condition {
  return requirement === "icebox" ? "freezer" : requirement;
}

export function requirementFromCondition(
  condition: Condition,
): ItemInput["storage_requirement"] {
  return condition === "freezer" ? "icebox" : condition;
}

export function categoryToUi(category: Category): NamedEntity {
  return {
    id: category.id,
    parentId: category.parent_id ?? null,
    ...(category.icon_slug ? { iconSlug: category.icon_slug } : {}),
    depth: category.depth,
    name: { fa: category.name_fa, en: category.name_en },
    active: category.active,
  };
}

export function locationToUi(location: ApiLocation): NamedEntity {
  const capability = location.storage_capability;
  return {
    id: location.id,
    ...(location.site_id ? { siteId: location.site_id } : {}),
    name: { fa: location.name_fa, en: location.name_en },
    active: location.is_active,
    type: capability
      ? conditionFromRequirement(capability as ItemInput["storage_requirement"])
      : undefined,
    // Present only when the caller may read balances; absent is not zero.
    ...(location.item_count !== undefined
      ? { itemCount: location.item_count }
      : {}),
  };
}

export function itemToUi(item: ApiItem): Item {
  const color = COLORS.find((candidate) => candidate === item.color);
  return {
    id: item.id,
    name: { fa: item.name_fa, en: item.name_en },
    categoryId: item.category_id,
    unit: API_UNIT_TO_UI[item.unit] ?? "each",
    condition: conditionFromRequirement(item.storage_requirement),
    glyph: item.glyph || "📦",
    imageSlug: item.image_slug ?? null,
    color: color ?? "sand",
    active: item.is_active,
    minStock: item.min_threshold > 0 ? item.min_threshold : undefined,
    // Present only on list and detail rows when the caller may read balances.
    ...(item.current_stock !== undefined ? { stock: item.current_stock } : {}),
    ...(item.stock_status !== undefined
      ? { stockStatus: item.stock_status }
      : {}),
  };
}

export function balancesToUi(
  balances: InventoryBalance[],
): Record<string, number> {
  const result: Record<string, number> = {};
  for (const balance of balances) {
    result[balanceKey(balance.item_id, balance.location_id)] =
      balance.current_stock;
  }
  return result;
}

const MOVEMENT_ACTIONS: Record<
  StockMovement["movement_type"],
  ActionType | null
> = {
  INBOUND: "receive",
  OUTBOUND: "consume",
  CONSUME: "consume",
  WASTE: "waste",
  ADJUSTMENT: "adjust",
  TRANSFER_OUT: "transfer",
  // Transfers are recorded as an out/in pair; the out row carries both ends.
  TRANSFER_IN: null,
};

/** Groups ledger rows into one transaction per batch, newest first. */
export function movementsToTransactions(
  movements: StockMovement[],
): InventoryTransaction[] {
  const groups = new Map<string, InventoryTransaction>();
  const transferIns: StockMovement[] = [];
  for (const movement of movements) {
    if (movement.movement_type === "TRANSFER_IN") {
      transferIns.push(movement);
      continue;
    }
    const type = MOVEMENT_ACTIONS[movement.movement_type];
    if (!type) continue;
    const key = movement.batch_id ?? movement.id;
    const incoming = movement.quantity >= 0;
    const line: MovementLine = {
      itemId: movement.item_id,
      quantity: Math.abs(movement.quantity),
      from:
        type === "transfer" ||
        type === "waste" ||
        type === "consume" ||
        (type === "adjust" && !incoming)
          ? movement.location_id
          : undefined,
      to:
        type === "receive" || (type === "adjust" && incoming)
          ? movement.location_id
          : type === "transfer"
            ? movement.to_location_id
            : undefined,
      reasonId: movement.reason_code,
      description: movement.notes ?? undefined,
    };
    const existing = groups.get(key);
    if (existing) {
      existing.lines.push(line);
    } else {
      groups.set(key, {
        id: key,
        type,
        userId: movement.operator_id,
        createdAt: movement.created_at,
        lines: [line],
      });
    }
  }
  // A transfer is an out/in pair; the in row supplies the destination.
  for (const movement of transferIns) {
    const group = groups.get(movement.batch_id ?? movement.id);
    const line = group?.lines.find(
      (candidate) => candidate.itemId === movement.item_id && !candidate.to,
    );
    if (line) line.to = movement.location_id;
  }
  return [...groups.values()].sort((a, b) =>
    b.createdAt.localeCompare(a.createdAt),
  );
}

/** Operators from the ledger directory who are not in the local people list. */
export function operatorsToUi(
  operators: MovementOperator[],
  known: User[],
): User[] {
  const knownIds = new Set(known.map((user) => user.id));
  return operators
    .filter((operator) => !knownIds.has(operator.operator_id))
    .map((operator) => ({
      id: operator.operator_id,
      name: displayName(operator.operator_name),
      phone: "",
      role: "staff" as const,
      active: true,
    }));
}

function slugify(value: string): string {
  return value
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/^-+|-+$/g, "")
    .slice(0, 40);
}

function suffix(random: () => number): string {
  return Math.floor(random() * 36 ** 4)
    .toString(36)
    .padStart(4, "0");
}

export function categoryInputFromUi(
  entry: NamedEntity,
  stored?: Category,
  random: () => number = Math.random,
): CategoryInput {
  const nameFa = entry.name.fa.trim();
  const inputNameEn = entry.name.en.trim();
  const nameEn =
    inputNameEn && inputNameEn !== nameFa ? inputNameEn : stored?.name_en;
  const parentId =
    entry.parentId !== undefined ? entry.parentId : stored?.parent_id;
  const iconSlug =
    entry.iconSlug !== undefined
      ? entry.iconSlug.trim() || undefined
      : stored?.icon_slug;
  return {
    slug: stored?.slug ?? `${slugify(nameFa) || "category"}-${suffix(random)}`,
    name_fa: nameFa,
    ...(nameEn ? { name_en: nameEn } : {}),
    ...(parentId !== undefined ? { parent_id: parentId } : {}),
    ...(iconSlug ? { icon_slug: iconSlug } : {}),
    ...(stored?.sort_order !== undefined
      ? { sort_order: stored.sort_order }
      : {}),
  };
}

export function locationInputFromUi(
  entry: NamedEntity,
  random: () => number = Math.random,
  siteId = "",
): LocationInput {
  const base = slugify(entry.name.fa).toUpperCase().slice(0, 22) || "LOC";
  return {
    site_id: entry.siteId ?? siteId,
    code: `${base}-${suffix(random).toUpperCase()}`,
    name_fa: entry.name.fa.trim(),
    type: "STORAGE",
    zone_slug: "inventory_storage",
    class_slug: "perishable",
    storage_capability:
      entry.type === "freezer" ||
      entry.type === "fridge" ||
      entry.type === "ambient"
        ? requirementFromCondition(entry.type)
        : null,
  };
}

/** Builds an item payload; `existing` preserves server-owned fields on edits. */
export function itemInputFromUi(
  item: Item,
  existing?: ApiItem,
  random: () => number = Math.random,
): ItemInput {
  return {
    category_id: item.categoryId,
    sku:
      existing?.sku ??
      `${slugify(item.name.fa).toUpperCase().slice(0, 20) || "ITEM"}-${suffix(random).toUpperCase()}`,
    name_fa: item.name.fa.trim(),
    unit: UI_UNIT_TO_API[item.unit],
    min_threshold: item.minStock ?? 0,
    warn_threshold: existing?.warn_threshold ?? null,
    storage_requirement: requirementFromCondition(item.condition),
    // An explicit choice (including null for "no logo") wins over the server value.
    image_slug:
      item.imageSlug !== undefined
        ? item.imageSlug
        : (existing?.image_slug ?? null),
    glyph: item.glyph,
    color: item.color,
  };
}
