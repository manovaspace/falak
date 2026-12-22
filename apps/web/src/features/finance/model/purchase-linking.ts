import type { EntryCreateLineInput } from "@falak/core";
import type {
  ReceiptLink,
  ReceiveAllocation,
  ReceiveAllocationWritable,
  UnbilledReceipt,
} from "@falak/core/api/generated";
import type { TransactionLine } from "../../../lib/api-types";
import type { Can } from "../../../lib/capabilities";
import {
  canReadEntries,
  canWriteEntries,
  type EntryPermissionSubject,
} from "../../../lib/entry-rules";
import type { MessageKey } from "../../../lib/i18n";

export const MAX_RECEIPT_LINK_BATCH = 50;

export type WizardReceiveAllocationDraft = {
  id: string;
  locationId: string;
  quantity: string;
};

export type WizardItemLineDraft = {
  id: string;
  itemId: string;
  description: string;
  quantity: string;
  supplierUnit?: string;
  unitPrice: string;
  receiveAllocations: WizardReceiveAllocationDraft[];
};

export type WizardAllocationError = {
  locationId?: MessageKey;
  quantity?: MessageKey;
};

export type WizardItemLineError = {
  description?: MessageKey;
  quantity?: MessageKey;
  unitPrice?: MessageKey;
  allocations: Record<string, WizardAllocationError>;
};

export type WizardItemLinesValidation = {
  requiredError?: MessageKey;
  byLineId: Record<string, WizardItemLineError>;
  hasErrors: boolean;
};

export function createEmptyReceiveAllocation(
  id: string,
): WizardReceiveAllocationDraft {
  return { id, locationId: "", quantity: "" };
}

export function createEmptyWizardItemLine(id: string): WizardItemLineDraft {
  return {
    id,
    itemId: "",
    description: "",
    quantity: "1",
    supplierUnit: "",
    unitPrice: "",
    receiveAllocations: [],
  };
}

/** Converts Persian/Arabic digits and Arabic decimal separators to ASCII. */
export function normalizeDecimalText(raw: string): string {
  return raw
    .replace(/[\u06F0-\u06F9]/g, (ch) =>
      String.fromCharCode(ch.charCodeAt(0) - 0x06f0 + 48),
    )
    .replace(/[\u0660-\u0669]/g, (ch) =>
      String.fromCharCode(ch.charCodeAt(0) - 0x0660 + 48),
    )
    .replace(/\u066B/g, ".")
    .replace(/[,\u066C\s]/g, "")
    .trim();
}

export function parsePositiveDecimal(raw: string): number | null {
  const normalized = normalizeDecimalText(raw);
  if (!normalized) return null;
  const parsed = Number(normalized);
  if (!Number.isFinite(parsed) || parsed <= 0) return null;
  return parsed;
}

export function parseNonNegativeDecimal(raw: string): number | null {
  const normalized = normalizeDecimalText(raw);
  if (!normalized) return 0;
  const parsed = Number(normalized);
  if (!Number.isFinite(parsed) || parsed < 0) return null;
  return parsed;
}

export function wizardLinesTotal(
  lines: readonly WizardItemLineDraft[],
): number {
  let total = 0;
  for (const line of lines) {
    const qty = parsePositiveDecimal(line.quantity);
    const price = parseNonNegativeDecimal(line.unitPrice);
    if (qty !== null && price !== null) {
      total += qty * price;
    }
  }
  return Math.round(total);
}

export function validateWizardItemLines(
  lines: readonly WizardItemLineDraft[],
  options: {
    entryType: string;
    inventoryEnabled: boolean;
    itemLinesMode?: "required" | "optional" | "hidden";
    enforceRequired?: boolean;
  },
): WizardItemLinesValidation {
  const byLineId: Record<string, WizardItemLineError> = {};
  if (options.entryType !== "out" || options.itemLinesMode === "hidden") {
    return { byLineId, hasErrors: false };
  }

  let requiredError: MessageKey | undefined;
  if (
    options.enforceRequired &&
    options.itemLinesMode === "required" &&
    lines.length === 0
  ) {
    requiredError = "purchaseLineRequiredError";
  }

  let hasErrors = Boolean(requiredError);
  for (const line of lines) {
    const lineErr: WizardItemLineError = { allocations: {} };
    if (!line.description.trim()) {
      lineErr.description = "purchaseLineDescRequired";
      hasErrors = true;
    }
    if (parsePositiveDecimal(line.quantity) === null) {
      lineErr.quantity = "purchaseLineQtyInvalid";
      hasErrors = true;
    }
    if (parseNonNegativeDecimal(line.unitPrice) === null) {
      lineErr.unitPrice = "purchaseLinePriceInvalid";
      hasErrors = true;
    }
    if (options.inventoryEnabled && line.itemId.trim()) {
      for (const alloc of line.receiveAllocations) {
        const allocErr: WizardAllocationError = {};
        if (!alloc.locationId.trim()) {
          allocErr.locationId = "purchaseAllocationLocationRequired";
          hasErrors = true;
        }
        if (parsePositiveDecimal(alloc.quantity) === null) {
          allocErr.quantity = "purchaseAllocationQtyInvalid";
          hasErrors = true;
        }
        if (allocErr.locationId || allocErr.quantity) {
          lineErr.allocations[alloc.id] = allocErr;
        }
      }
    }
    byLineId[line.id] = lineErr;
  }

  return { requiredError, byLineId, hasErrors };
}

export function wizardLinesToEntryLines(
  lines: readonly WizardItemLineDraft[],
  options: {
    entryType: string;
    inventoryEnabled: boolean;
  },
): EntryCreateLineInput[] {
  if (options.entryType !== "out" || lines.length === 0) return [];
  const out: EntryCreateLineInput[] = [];
  for (const line of lines) {
    const qty = parsePositiveDecimal(line.quantity) ?? 1;
    const unitPrice = parseNonNegativeDecimal(line.unitPrice) ?? 0;
    const totalPrice = Math.round(qty * unitPrice * 100) / 100;
    const itemId = line.itemId.trim();
    const supplierUnit = line.supplierUnit?.trim();
    const receiveAllocations: ReceiveAllocationWritable[] =
      options.inventoryEnabled && itemId
        ? line.receiveAllocations
            .filter((alloc) => alloc.locationId.trim().length > 0)
            .map((alloc) => ({
              location_id: alloc.locationId.trim(),
              quantity: parsePositiveDecimal(alloc.quantity) ?? 0,
            }))
            .filter((alloc) => alloc.quantity > 0)
        : [];
    out.push({
      ...(itemId ? { item_id: itemId } : {}),
      description: line.description.trim(),
      quantity: qty,
      ...(options.inventoryEnabled && itemId && supplierUnit
        ? { supplier_unit: supplierUnit }
        : {}),
      unit_price: unitPrice,
      total_price: totalPrice,
      ...(receiveAllocations.length > 0
        ? { receive_allocations: receiveAllocations }
        : {}),
    });
  }
  return out;
}

export function allReceiveAllocationsFailed(
  allocations: readonly ReceiveAllocation[] | undefined,
): boolean {
  return Boolean(
    allocations &&
      allocations.length > 0 &&
      allocations.every((alloc) => alloc.status === "failed"),
  );
}

export function isPostedNonVoidOutEntry(
  entry: EntryPermissionSubject | null | undefined,
): boolean {
  if (!entry) return false;
  if (entry.type !== "out") return false;
  if (entry.recordStatus === "void" || entry.recordStatus === "draft") {
    return false;
  }
  return true;
}

export function canWritePurchaseLinks(
  can: Can,
  entry: EntryPermissionSubject | null | undefined,
): boolean {
  if (!isPostedNonVoidOutEntry(entry)) return false;
  if (entry?.allowedActions !== undefined) {
    return entry.allowedActions.includes("edit");
  }
  return canWriteEntries(can);
}

export function canCorrectLineAllocations(
  can: Can,
  entry: EntryPermissionSubject | null | undefined,
  line: Pick<TransactionLine, "item_id" | "receive_allocations">,
  inventoryEnabled: boolean,
): boolean {
  if (!inventoryEnabled) return false;
  if (!line.item_id) return false;
  if (!allReceiveAllocationsFailed(line.receive_allocations)) return false;
  return canWritePurchaseLinks(can, entry);
}

export function canReadLineReceiptLinks(
  can: Can,
  entry: EntryPermissionSubject | null | undefined,
  line: Pick<TransactionLine, "item_id">,
): boolean {
  if (!isPostedNonVoidOutEntry(entry)) return false;
  if (!line.item_id) return false;
  return canReadEntries(can);
}

export function canBrowseUnbilledReceipts(can: Can): boolean {
  return can("finance.entries.read");
}

export function receiveAllocationStatusKey(
  status?: ReceiveAllocation["status"],
): MessageKey {
  switch (status) {
    case "recorded":
      return "purchaseAllocStatusRecorded";
    case "failed":
      return "purchaseAllocStatusFailed";
    default:
      return "purchaseAllocStatusPending";
  }
}

export function receiveAllocationErrorMessageKey(
  errorCode?: string,
): MessageKey {
  switch (errorCode) {
    case "storage_mismatch":
      return "purchaseAllocErrorStorageMismatch";
    case "location_not_found":
      return "purchaseAllocErrorLocationNotFound";
    case "item_not_found":
      return "purchaseAllocErrorItemNotFound";
    case "invalid_quantity":
      return "purchaseAllocErrorInvalidQty";
    case "module_not_enabled":
      return "purchaseModuleNotEnabledError";
    default:
      return "purchaseAllocErrorGeneric";
  }
}

export function validateAllocationCorrection(
  allocations: readonly { locationId: string; quantity: string }[],
  expectedCount: number,
): {
  valid: boolean;
  formError?: MessageKey;
  rowErrors: Record<number, { locationId?: MessageKey; quantity?: MessageKey }>;
} {
  const rowErrors: Record<
    number,
    { locationId?: MessageKey; quantity?: MessageKey }
  > = {};
  if (allocations.length !== expectedCount || expectedCount <= 0) {
    return {
      valid: false,
      formError: "purchaseAllocCorrectCountMismatch",
      rowErrors,
    };
  }
  let valid = true;
  allocations.forEach((alloc, idx) => {
    const err: { locationId?: MessageKey; quantity?: MessageKey } = {};
    if (!alloc.locationId.trim()) {
      err.locationId = "purchaseAllocationLocationRequired";
      valid = false;
    }
    if (parsePositiveDecimal(alloc.quantity) === null) {
      err.quantity = "purchaseAllocationQtyInvalid";
      valid = false;
    }
    if (err.locationId || err.quantity) {
      rowErrors[idx] = err;
    }
  });
  return { valid, rowErrors };
}

export function filterMatchingUnbilledReceipts(
  receipts: readonly UnbilledReceipt[],
  itemId: string,
  activeLinks: readonly ReceiptLink[],
  query: string,
  resolveSiteName: (siteId: string) => string,
): Array<{ receipt: UnbilledReceipt; matchingQuantity: number }> {
  const linkedBatches = new Set(activeLinks.map((link) => link.batch_id));
  const needle = query.trim().toLocaleLowerCase();
  const out: Array<{ receipt: UnbilledReceipt; matchingQuantity: number }> = [];
  for (const receipt of receipts) {
    if (linkedBatches.has(receipt.id)) continue;
    let matchingQuantity = 0;
    for (const line of receipt.lines) {
      if (line.item_id === itemId) {
        matchingQuantity += line.quantity;
      }
    }
    if (matchingQuantity <= 0) continue;
    if (needle) {
      const supplier = (receipt.supplier_name ?? "").toLocaleLowerCase();
      const siteName = resolveSiteName(receipt.site_id).toLocaleLowerCase();
      if (!supplier.includes(needle) && !siteName.includes(needle)) {
        continue;
      }
    }
    out.push({ receipt, matchingQuantity });
  }
  return out;
}

export function shortUuidLabel(id: string): string {
  return id.length > 8 ? id.slice(0, 8) : id;
}
