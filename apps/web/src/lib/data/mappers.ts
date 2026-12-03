import { balanceKey } from "@falak/core";
import type {
  Entry as ApiEntry,
  EntryPayment as ApiEntryPayment,
  Expense as ApiExpense,
  ExpensePayment as ApiExpensePayment,
  Item as ApiItem,
  Location as ApiLocation,
  ExpenseSummary as ApiPartySummary,
  Category,
  CategoryInput,
  CreateExpenseData,
  InventoryBalance,
  ItemInput,
  LocationInput,
  MovementOperator,
  StockMovement,
} from "@falak/core/api/generated";
import { displayName } from "../display-name";
import { tehranCalendarDay } from "../expense-edit";
import type {
  ActionType,
  Expense,
  ExpenseDraft,
  ExpensePayment,
  Item,
  MovementLine,
  NamedEntity,
  Transaction,
  User,
} from "../store";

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

export function optionalNumber(
  value: string | null | undefined,
): number | undefined {
  if (value === null || value === undefined || value === "") return undefined;
  const parsed = Number(value);
  return Number.isFinite(parsed) ? parsed : undefined;
}

/** Maps one ledger row; voided rows stay in the list for audit. */
export function paymentToUi(payment: ApiExpensePayment): ExpensePayment {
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

function mapClosedPaymentMethod(method: string): ExpensePayment["method"] {
  switch (method) {
    case "cash":
    case "cheque":
    case "other":
      return method;
    case "card_on_pos":
    case "card_to_card":
      return "card";
    case "bank_transfer":
      return "transfer";
    default:
      return "other";
  }
}

/** Maps an M1 EntryPayment row into the UI payment shape. */
export function entryPaymentToUi(payment: ApiEntryPayment): ExpensePayment {
  const allocatedMinor = optionalNumber(payment.allocated_minor_units);
  const amount =
    allocatedMinor !== undefined
      ? allocatedMinor / 10
      : (optionalNumber(payment.entered_amount) ?? 0);
  return {
    id: payment.id,
    amount,
    paidAt: payment.paid_at,
    recordedAt: payment.recorded_at,
    method: mapClosedPaymentMethod(payment.method),
    reference: payment.reference ?? undefined,
    note: payment.note ?? undefined,
    recordedByName: payment.recorded_by_name,
    voidedAt: payment.voided_at ?? undefined,
    voidReason: payment.void_reason ?? undefined,
  };
}

/** Totals of the expenses that name one finance account or provider, in Toman. */
export type PartySummary = {
  expenseCount: number;
  total: number;
  paid: number;
  remaining: number;
  unpaidCount: number;
};

/** Maps the API summary with the same Toman converter the expense amounts use. */
export function partySummaryToUi(summary: ApiPartySummary): PartySummary {
  return {
    expenseCount: summary.expense_count,
    total: optionalNumber(summary.total_entered_amount) ?? 0,
    paid: optionalNumber(summary.paid_entered_amount) ?? 0,
    remaining: optionalNumber(summary.remaining_entered_amount) ?? 0,
    unpaidCount: summary.unpaid_count,
  };
}

export function expenseToUi(expense: ApiExpense): Expense {
  return {
    id: expense.id,
    version: expense.version,
    recordStatus: expense.record_status ?? undefined,
    title: expense.title ?? undefined,
    categoryId: expense.category_id,
    categoryNameFA: expense.category_name_fa,
    categoryNameEN: expense.category_name_en,
    amount: optionalNumber(expense.entered_amount) ?? 0,
    dueOn: expense.due_on ?? undefined,
    // Rows written before the payment ledger existed have no totals; default
    // rather than emit NaN.
    paid: optionalNumber(expense.paid_entered_amount) ?? 0,
    remaining: optionalNumber(expense.remaining_entered_amount) ?? 0,
    status: expense.status ?? "unpaid",
    isOverdue: expense.is_overdue ?? false,
    payments: (expense.payments ?? []).map(paymentToUi),
    quantity: optionalNumber(expense.quantity),
    quantityUnit: expense.quantity_unit ?? undefined,
    notes: expense.notes ?? undefined,
    purchaseAt: expense.purchase_at,
    uploaderSubject: expense.uploader_subject,
    uploaderName: expense.uploader_name,
    accountId: expense.account_id ?? undefined,
    accountName: expense.account_name ?? undefined,
    providerId: expense.provider_id ?? undefined,
    providerName: expense.provider_name ?? undefined,
    siteId: expense.site_id ?? undefined,
    originalFilename: expense.original_filename ?? undefined,
    mediaType: expense.media_type ?? undefined,
    fileSize: expense.file_size ?? undefined,
    createdAt: expense.created_at,
  };
}

function minorUnitsToToman(
  minor: string | null | undefined,
  fallback = 0,
): number {
  const parsed = optionalNumber(minor);
  return parsed !== undefined ? parsed / 10 : fallback;
}

/** Maps a unified M1 Entry (`in`, `out`, `transfer`, or system entry) to the UI shape. */
export function entryToUi(entry: ApiEntry): Expense {
  const amount = optionalNumber(entry.entered_amount) ?? 0;
  const paid = minorUnitsToToman(entry.amount_paid_units, 0);
  const remaining = minorUnitsToToman(
    entry.amount_remaining_units,
    Math.max(0, amount - paid),
  );
  const todayTehran = tehranCalendarDay();
  const isOverdue = Boolean(
    entry.type !== "transfer" &&
      entry.record_status !== "void" &&
      entry.due_on &&
      remaining > 0 &&
      entry.due_on < todayTehran,
  );
  const firstAttachment = entry.attachments?.[0];
  return {
    id: entry.id,
    type: entry.type,
    nature: entry.nature ?? undefined,
    version: entry.version,
    recordStatus: entry.record_status,
    title: entry.title ?? undefined,
    categoryId: entry.category_id ?? "",
    categoryNameFA: entry.category_name_fa ?? undefined,
    categoryNameEN: entry.category_name_en ?? undefined,
    amount,
    dueOn: entry.due_on ?? undefined,
    periodFrom: entry.period_from ?? undefined,
    periodTo: entry.period_to ?? undefined,
    paid,
    remaining,
    status: entry.payment_status ?? "unpaid",
    isOverdue,
    payments: (entry.payments ?? []).map(entryPaymentToUi),
    quantity: optionalNumber(entry.quantity),
    quantityUnit: entry.quantity_unit ?? undefined,
    notes: entry.notes ?? undefined,
    purchaseAt: entry.occurred_at || entry.purchase_at,
    uploaderSubject: entry.uploader_subject || entry.recorded_by_subject,
    uploaderName: entry.uploader_name || entry.recorded_by_name,
    accountId: entry.money_account_id ?? entry.account_id ?? undefined,
    accountName: entry.money_account_name ?? entry.account_name ?? undefined,
    moneyAccountId: entry.money_account_id ?? entry.account_id ?? undefined,
    moneyAccountName:
      entry.money_account_name ?? entry.account_name ?? undefined,
    toMoneyAccountId: entry.to_money_account_id ?? undefined,
    toMoneyAccountName: entry.to_money_account_name ?? undefined,
    providerId: entry.provider_id ?? entry.counterparty_party_id ?? undefined,
    providerName: entry.provider_name ?? entry.counterparty_name ?? undefined,
    counterpartyPartyId:
      entry.counterparty_party_id ?? entry.provider_id ?? undefined,
    counterpartyName:
      entry.counterparty_name ?? entry.provider_name ?? undefined,
    personPartyId: entry.person_party_id ?? undefined,
    personName: entry.person_name ?? undefined,
    siteId: entry.site_id ?? undefined,
    originalFilename:
      entry.original_filename ??
      firstAttachment?.original_filename ??
      undefined,
    mediaType: entry.media_type ?? firstAttachment?.media_type ?? undefined,
    fileSize: entry.file_size ?? firstAttachment?.size_bytes ?? undefined,
    attachments: entry.attachments ?? [],
    attachmentCount: entry.attachment_count ?? entry.attachments?.length ?? 0,
    hasReceipt: entry.has_receipt ?? false,
    valuations: entry.valuations ?? [],
    allowedActions: entry.allowed_actions,
    voidedAt: entry.voided_at ?? undefined,
    voidReason: entry.void_reason ?? undefined,
    createdAt: entry.created_at,
  };
}

/** Multipart body for the expense upload; amounts travel as exact decimal strings. */
export function expenseDraftToBody(
  draft: ExpenseDraft,
): CreateExpenseData["body"] {
  return {
    category_id: draft.categoryId,
    amount: String(draft.amount),
    purchase_at: draft.purchaseAt,
    ...(draft.file ? { file: draft.file } : {}),
    ...(draft.title ? { title: draft.title } : {}),
    ...(draft.notes ? { notes: draft.notes } : {}),
    ...(draft.dueOn ? { due_on: draft.dueOn } : {}),
    ...(draft.accountId ? { account_id: draft.accountId } : {}),
    ...(draft.providerId ? { provider_id: draft.providerId } : {}),
    ...(draft.siteId ? { site_id: draft.siteId } : {}),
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
