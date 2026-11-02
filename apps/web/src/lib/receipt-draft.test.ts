import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  clearReceiptDraft,
  type DraftStorage,
  draftForStorage,
  isEmptyReceiptDraft,
  MAX_DRAFT_IMAGE_CHARS,
  RECEIPT_DRAFT_STORAGE_KEY,
  type ReceiptWizardDraft,
  readReceiptDraft,
  writeReceiptDraft,
} from "./receipt-draft";

function memoryStorage(): DraftStorage & { data: Map<string, string> } {
  const data = new Map<string, string>();
  return {
    data,
    getItem: (key) => data.get(key) ?? null,
    setItem: (key, value) => {
      data.set(key, value);
    },
    removeItem: (key) => {
      data.delete(key);
    },
  };
}

const draft = (
  overrides: Partial<ReceiptWizardDraft> = {},
): ReceiptWizardDraft => ({
  step: 1,
  amount: "250000",
  categoryId: "ingredients",
  title: "بازار",
  purchaseDate: "2026-11-01",
  paymentChoice: "later",
  dueOn: "2026-11-08",
  notes: "سبزی و میوه",
  ...overrides,
});

describe("receipt draft storage", () => {
  it("restores the draft saved for the same account", () => {
    const storage = memoryStorage();
    assert.equal(writeReceiptDraft(storage, "u1", draft()), true);
    assert.deepEqual(readReceiptDraft(storage, "u1"), draft());
  });

  it("keeps one draft per account", () => {
    const storage = memoryStorage();
    writeReceiptDraft(storage, "u1", draft({ title: "one" }));
    writeReceiptDraft(storage, "u2", draft({ title: "two" }));
    assert.equal(readReceiptDraft(storage, "u1")?.title, "one");
    assert.equal(readReceiptDraft(storage, "u2")?.title, "two");
  });

  it("returns null when nothing is stored or the JSON is corrupt", () => {
    const storage = memoryStorage();
    assert.equal(readReceiptDraft(storage, "u1"), null);
    storage.setItem(RECEIPT_DRAFT_STORAGE_KEY, "{not json");
    assert.equal(readReceiptDraft(storage, "u1"), null);
    storage.setItem(RECEIPT_DRAFT_STORAGE_KEY, "[]");
    assert.equal(readReceiptDraft(storage, "u1"), null);
  });

  it("ignores malformed entries and keeps valid ones", () => {
    const storage = memoryStorage();
    storage.setItem(
      RECEIPT_DRAFT_STORAGE_KEY,
      JSON.stringify({ bad: "nope", good: { amount: "10" } }),
    );
    assert.equal(readReceiptDraft(storage, "bad"), null);
    assert.equal(readReceiptDraft(storage, "good")?.amount, "10");
    assert.equal(readReceiptDraft(storage, "good")?.paymentChoice, "paid");
    assert.equal(readReceiptDraft(storage, "good")?.step, 0);
  });

  it("clears only one account and removes the key when it was the last", () => {
    const storage = memoryStorage();
    writeReceiptDraft(storage, "u1", draft());
    writeReceiptDraft(storage, "u2", draft());
    clearReceiptDraft(storage, "u1");
    assert.equal(readReceiptDraft(storage, "u1"), null);
    assert.notEqual(readReceiptDraft(storage, "u2"), null);
    clearReceiptDraft(storage, "u2");
    assert.equal(storage.data.has(RECEIPT_DRAFT_STORAGE_KEY), false);
  });

  it("reports a refused write instead of throwing", () => {
    const storage: DraftStorage = {
      getItem: () => null,
      setItem: () => {
        throw new Error("quota");
      },
      removeItem: () => undefined,
    };
    assert.equal(writeReceiptDraft(storage, "u1", draft()), false);
  });

  it("keeps a small photo and drops one over the budget", () => {
    const storage = memoryStorage();
    writeReceiptDraft(
      storage,
      "u1",
      draft({ imageData: "data:image/png;base64,AAAA", imageSize: 3 }),
    );
    assert.equal(
      readReceiptDraft(storage, "u1")?.imageData,
      "data:image/png;base64,AAAA",
    );

    const huge = draftForStorage(
      draft({ imageData: "x".repeat(MAX_DRAFT_IMAGE_CHARS + 1) }),
    );
    assert.equal(huge.imageData, undefined);
    assert.equal(huge.amount, "250000");
  });

  it("treats a draft with no text and no photo as empty", () => {
    assert.equal(
      isEmptyReceiptDraft(
        draft({ amount: "", title: "", notes: "", dueOn: "" }),
      ),
      true,
    );
    assert.equal(isEmptyReceiptDraft(draft({ amount: "" })), false);
  });
});
