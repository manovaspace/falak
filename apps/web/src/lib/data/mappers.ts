import { balanceKey } from "@falak/core";
import type {
  Item as ApiItem,
  Location as ApiLocation,
  Receipt as ApiReceipt,
  ReceiptPayment as ApiReceiptPayment,
  Category,
  CategoryInput,
  CreateReceiptData,
  InventoryBalance,
  ItemInput,
  LocationInput,
  MovementOperator,
  StockMovement,
} from "@falak/core/api/generated";
import { displayName } from "../display-name";
import type {
  ActionType,
  Item,
  MovementLine,
  NamedEntity,
  Receipt,
  ReceiptDraft,
  ReceiptPayment,
  Transaction,
  User,
} from "../store";

/** Waste reasons are a fixed server-side list; the API rejects anything else. */
export const WASTE_REASON_CODES = [
  "spoiled",
  "damaged",
  "prep_error",
  "other",
] as const;
export type WasteReasonCode = (typeof WASTE_REASON_CODES)[number];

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
    name: { fa: category.name_fa, en: category.name_en },
    active: category.active,
  };
}

export function locationToUi(location: ApiLocation): NamedEntity {
  const capability = location.storage_capability;
  return {
    id: location.id,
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
): Transaction[] {
  const groups = new Map<string, Transaction>();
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
  random: () => number = Math.random,
): CategoryInput {
  return {
    slug: `${slugify(entry.name.fa) || "category"}-${suffix(random)}`,
    name_fa: entry.name.fa.trim(),
  };
}

export function locationInputFromUi(
  entry: NamedEntity,
  random: () => number = Math.random,
): LocationInput {
  const base = slugify(entry.name.fa).toUpperCase().slice(0, 22) || "LOC";
  return {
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

function optionalNumber(value: string | null | undefined): number | undefined {
  if (value === null || value === undefined || value === "") return undefined;
  const parsed = Number(value);
  return Number.isFinite(parsed) ? parsed : undefined;
}

/** Maps one ledger row; voided rows stay in the list for audit. */
export function paymentToUi(payment: ApiReceiptPayment): ReceiptPayment {
  return {
    id: payment.id,
    amount: optionalNumber(payment.entered_amount) ?? 0,
    paidAt: payment.paid_at,
    recordedAt: payment.recorded_at,
    method: payment.method,
    reference: payment.reference ?? undefined,
    note: payment.note ?? undefined,
    recordedByName: payment.recorded_by_name,
    voidedAt: payment.voided_at ?? undefined,
    voidReason: payment.void_reason ?? undefined,
  };
}

/** Payer and receiver fields the API adds to receipt responses and the upload form. */
type ApiReceiptParties = {
  payer_account_id?: string | null;
  payer_account_name?: string | null;
  receiver_id?: string | null;
  receiver_name?: string | null;
};

/** Upload body with the payer and receiver fields the generated type does not list yet. */
type ReceiptUploadBody = CreateReceiptData["body"] & {
  payer_account_id?: string;
  receiver_id?: string;
};

export function receiptToUi(receipt: ApiReceipt & ApiReceiptParties): Receipt {
  return {
    id: receipt.id,
    version: receipt.version,
    title: receipt.title ?? undefined,
    categoryId: receipt.category_id,
    categoryNameFA: receipt.category_name_fa,
    categoryNameEN: receipt.category_name_en,
    amount: optionalNumber(receipt.entered_amount) ?? 0,
    dueOn: receipt.due_on ?? undefined,
    // Rows written before the payment ledger existed have no totals; default
    // rather than emit NaN.
    paid: optionalNumber(receipt.paid_entered_amount) ?? 0,
    remaining: optionalNumber(receipt.remaining_entered_amount) ?? 0,
    status: receipt.status ?? "unpaid",
    isOverdue: receipt.is_overdue ?? false,
    payments: (receipt.payments ?? []).map(paymentToUi),
    quantity: optionalNumber(receipt.quantity),
    quantityUnit: receipt.quantity_unit ?? undefined,
    notes: receipt.notes ?? undefined,
    purchaseAt: receipt.purchase_at,
    uploaderSubject: receipt.uploader_subject,
    uploaderName: receipt.uploader_name,
    payerAccountId: receipt.payer_account_id ?? undefined,
    payerAccountName: receipt.payer_account_name ?? undefined,
    receiverId: receipt.receiver_id ?? undefined,
    receiverName: receipt.receiver_name ?? undefined,
    originalFilename: receipt.original_filename ?? undefined,
    mediaType: receipt.media_type ?? undefined,
    fileSize: receipt.file_size ?? undefined,
    createdAt: receipt.created_at,
  };
}

/** Multipart body for the receipt upload; amounts travel as exact decimal strings. */
export function receiptDraftToBody(draft: ReceiptDraft): ReceiptUploadBody {
  return {
    category_id: draft.categoryId,
    amount: String(draft.amount),
    purchase_at: draft.purchaseAt,
    ...(draft.file ? { file: draft.file } : {}),
    ...(draft.title ? { title: draft.title } : {}),
    ...(draft.notes ? { notes: draft.notes } : {}),
    ...(draft.dueOn ? { due_on: draft.dueOn } : {}),
    ...(draft.payerAccountId ? { payer_account_id: draft.payerAccountId } : {}),
    ...(draft.receiverId ? { receiver_id: draft.receiverId } : {}),
    // A zero first payment means "unpaid", not a zero-amount ledger row.
    ...(draft.paidAmount !== undefined && draft.paidAmount > 0
      ? {
          paid_amount: String(draft.paidAmount),
          payment_method: draft.paymentMethod ?? "cash",
          ...(draft.paidAt ? { paid_at: draft.paidAt } : {}),
        }
      : {}),
    ...(draft.quantity !== undefined && draft.quantityUnit
      ? { quantity: String(draft.quantity), quantity_unit: draft.quantityUnit }
      : {}),
  };
}
