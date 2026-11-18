import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  clearExpenseDraft,
  type DraftStorage,
  draftForStorage,
  EXPENSE_DRAFT_STORAGE_KEY,
  type ExpenseWizardDraft,
  isEmptyExpenseDraft,
  MAX_DRAFT_IMAGE_CHARS,
  readExpenseDraft,
  writeExpenseDraft,
} from "./expense-draft";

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
  overrides: Partial<ExpenseWizardDraft> = {},
): ExpenseWizardDraft => ({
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

describe("expense draft storage", () => {
  it("restores the draft saved for the same account", () => {
    const storage = memoryStorage();
    assert.equal(writeExpenseDraft(storage, "u1", draft()), true);
    assert.deepEqual(readExpenseDraft(storage, "u1"), draft());
  });

  it("keeps one draft per account", () => {
    const storage = memoryStorage();
    writeExpenseDraft(storage, "u1", draft({ title: "one" }));
    writeExpenseDraft(storage, "u2", draft({ title: "two" }));
    assert.equal(readExpenseDraft(storage, "u1")?.title, "one");
    assert.equal(readExpenseDraft(storage, "u2")?.title, "two");
  });

  it("returns null when nothing is stored or the JSON is corrupt", () => {
    const storage = memoryStorage();
    assert.equal(readExpenseDraft(storage, "u1"), null);
    storage.setItem(EXPENSE_DRAFT_STORAGE_KEY, "{not json");
    assert.equal(readExpenseDraft(storage, "u1"), null);
    storage.setItem(EXPENSE_DRAFT_STORAGE_KEY, "[]");
    assert.equal(readExpenseDraft(storage, "u1"), null);
  });

  it("ignores malformed entries and keeps valid ones", () => {
    const storage = memoryStorage();
    storage.setItem(
      EXPENSE_DRAFT_STORAGE_KEY,
      JSON.stringify({ bad: "nope", good: { amount: "10" } }),
    );
    assert.equal(readExpenseDraft(storage, "bad"), null);
    assert.equal(readExpenseDraft(storage, "good")?.amount, "10");
    assert.equal(readExpenseDraft(storage, "good")?.paymentChoice, "paid");
    assert.equal(readExpenseDraft(storage, "good")?.step, 0);
  });

  it("clears only one account and removes the key when it was the last", () => {
    const storage = memoryStorage();
    writeExpenseDraft(storage, "u1", draft());
    writeExpenseDraft(storage, "u2", draft());
    clearExpenseDraft(storage, "u1");
    assert.equal(readExpenseDraft(storage, "u1"), null);
    assert.notEqual(readExpenseDraft(storage, "u2"), null);
    clearExpenseDraft(storage, "u2");
    assert.equal(storage.data.has(EXPENSE_DRAFT_STORAGE_KEY), false);
  });

  it("reports a refused write instead of throwing", () => {
    const storage: DraftStorage = {
      getItem: () => null,
      setItem: () => {
        throw new Error("quota");
      },
      removeItem: () => undefined,
    };
    assert.equal(writeExpenseDraft(storage, "u1", draft()), false);
  });

  it("keeps a small photo and drops one over the budget", () => {
    const storage = memoryStorage();
    writeExpenseDraft(
      storage,
      "u1",
      draft({ imageData: "data:image/png;base64,AAAA", imageSize: 3 }),
    );
    assert.equal(
      readExpenseDraft(storage, "u1")?.imageData,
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
      isEmptyExpenseDraft(
        draft({ amount: "", title: "", notes: "", dueOn: "" }),
      ),
      true,
    );
    assert.equal(isEmptyExpenseDraft(draft({ amount: "" })), false);
  });
});
