import { draftKey, isSignedOut } from "./drafts";

/**
 * Expense wizard draft, kept per organization and signed-in account so an
 * expired session does not throw away what the operator already typed or
 * attached, and so one organization's draft never shows in another.
 *
 * The photo is stored as a data URL only while it fits the localStorage
 * budget; a larger photo is dropped and its text fields are kept. All
 * functions take the storage they read or write, so the module never touches
 * `window` and stays testable.
 */

/** The storage key of one organization's expense drafts (one map per key). */
export function expenseDraftKey(orgId: string): string {
  return draftKey(orgId, "expenses");
}

/** About 1.5 MiB of base64, leaving room for the rest of the browser data. */
export const MAX_DRAFT_IMAGE_CHARS = 2_000_000;

export type ExpenseWizardDraft = {
  /** 0 is the image step, 1 is the details step. */
  step: 0 | 1;
  amount: string;
  categoryId: string;
  title: string;
  purchaseDate: string;
  /** Paid Toman digits; ignored while `paidAll` is set (the total is paid then). */
  paidAmount: string;
  /** "Paid in full" box: the paid amount follows the total. */
  paidAll: boolean;
  accountId: string;
  providerId: string;
  dueOn: string;
  notes: string;
  /** Data URL of the attached photo; present only when it fits the budget. */
  imageData?: string;
  imageName?: string;
  imageType?: string;
  imageSize?: number;
};

export type DraftStorage = {
  getItem(key: string): string | null;
  setItem(key: string, value: string): void;
  removeItem(key: string): void;
};

type StoredDrafts = Record<string, ExpenseWizardDraft>;

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null;
}

function text(value: unknown, fallback: string): string {
  return typeof value === "string" ? value : fallback;
}

function optionalText(value: unknown): string | undefined {
  return typeof value === "string" && value ? value : undefined;
}

function optionalNumber(value: unknown): number | undefined {
  return typeof value === "number" && Number.isFinite(value)
    ? value
    : undefined;
}

function parseDraft(value: unknown): ExpenseWizardDraft | null {
  if (!isRecord(value)) return null;
  const imageData = optionalText(value.imageData);
  return {
    step: value.step === 1 ? 1 : 0,
    amount: text(value.amount, ""),
    categoryId: text(value.categoryId, ""),
    title: text(value.title, ""),
    purchaseDate: text(value.purchaseDate, ""),
    paidAmount: text(value.paidAmount, ""),
    paidAll: value.paidAll === true,
    // Drafts saved before the account/provider rename kept these as
    // payerAccountId and receiverId; read them so an in-progress draft survives.
    accountId: text(value.accountId ?? value.payerAccountId, ""),
    providerId: text(value.providerId ?? value.receiverId, ""),
    dueOn: text(value.dueOn, ""),
    notes: text(value.notes, ""),
    ...(imageData
      ? {
          imageData,
          imageName: optionalText(value.imageName),
          imageType: optionalText(value.imageType),
          imageSize: optionalNumber(value.imageSize),
        }
      : {}),
  };
}

function readAll(storage: DraftStorage, orgId: string): StoredDrafts {
  try {
    const raw = storage.getItem(expenseDraftKey(orgId));
    if (!raw) return {};
    const parsed: unknown = JSON.parse(raw);
    if (!isRecord(parsed)) return {};
    const drafts: StoredDrafts = {};
    for (const [userId, value] of Object.entries(parsed)) {
      const draft = parseDraft(value);
      if (draft) drafts[userId] = draft;
    }
    return drafts;
  } catch {
    return {};
  }
}

/**
 * The saved draft for one account in one organization, or null when there is
 * none. An empty organization id reads nothing.
 */
export function readExpenseDraft(
  storage: DraftStorage,
  orgId: string,
  userId: string,
): ExpenseWizardDraft | null {
  if (!orgId) return null;
  return readAll(storage, orgId)[userId] ?? null;
}

/**
 * Drop a photo that would blow the storage budget. The text fields still
 * survive, so a big attachment costs the image, not the whole draft.
 */
export function draftForStorage(draft: ExpenseWizardDraft): ExpenseWizardDraft {
  if (draft.imageData && draft.imageData.length > MAX_DRAFT_IMAGE_CHARS) {
    const rest = { ...draft };
    delete rest.imageData;
    delete rest.imageName;
    delete rest.imageType;
    delete rest.imageSize;
    return rest;
  }
  return draft;
}

/** True when the operator has entered nothing worth restoring. */
export function isEmptyExpenseDraft(draft: ExpenseWizardDraft): boolean {
  return (
    !draft.amount.trim() &&
    !draft.title.trim() &&
    !draft.notes.trim() &&
    !draft.paidAmount.trim() &&
    !draft.accountId &&
    !draft.providerId &&
    !draft.dueOn &&
    !draft.imageData
  );
}

/**
 * Save one account's draft in one organization. Returns false when the
 * browser refuses the write or the organization id is empty.
 */
export function writeExpenseDraft(
  storage: DraftStorage,
  orgId: string,
  userId: string,
  draft: ExpenseWizardDraft,
): boolean {
  if (!orgId || isSignedOut()) return false;
  const drafts = readAll(storage, orgId);
  drafts[userId] = draftForStorage(draft);
  try {
    storage.setItem(expenseDraftKey(orgId), JSON.stringify(drafts));
    return true;
  } catch {
    return false;
  }
}

/**
 * Remove one account's draft in one organization; the storage key goes when
 * no drafts remain.
 */
export function clearExpenseDraft(
  storage: DraftStorage,
  orgId: string,
  userId: string,
): void {
  if (!orgId || isSignedOut()) return;
  const drafts = readAll(storage, orgId);
  if (!(userId in drafts)) return;
  delete drafts[userId];
  try {
    if (Object.keys(drafts).length === 0) {
      storage.removeItem(expenseDraftKey(orgId));
    } else {
      storage.setItem(expenseDraftKey(orgId), JSON.stringify(drafts));
    }
  } catch {
    // A failed cleanup is not worth failing the screen for.
  }
}
