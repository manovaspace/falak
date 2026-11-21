import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { clearSignedOut, markSignedOut } from "./drafts";
import {
  clearExpenseDraft,
  type DraftStorage,
  draftForStorage,
  type ExpenseWizardDraft,
  expenseDraftKey,
  isEmptyExpenseDraft,
  MAX_DRAFT_IMAGE_CHARS,
  readExpenseDraft,
  writeExpenseDraft,
} from "./expense-draft";

const ORG = "org-1";
const KEY = expenseDraftKey(ORG);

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
  paidAmount: "100000",
  paidAll: false,
  accountId: "account-1",
  providerId: "provider-1",
  dueOn: "2026-11-08",
  notes: "سبزی و میوه",
  ...overrides,
});

describe("expense draft storage", () => {
  it("restores the draft saved for the same account", () => {
    const storage = memoryStorage();
    assert.equal(writeExpenseDraft(storage, ORG, "u1", draft()), true);
    assert.deepEqual(readExpenseDraft(storage, ORG, "u1"), draft());
  });

  it("keeps one draft per account", () => {
    const storage = memoryStorage();
    writeExpenseDraft(storage, ORG, "u1", draft({ title: "one" }));
    writeExpenseDraft(storage, ORG, "u2", draft({ title: "two" }));
    assert.equal(readExpenseDraft(storage, ORG, "u1")?.title, "one");
    assert.equal(readExpenseDraft(storage, ORG, "u2")?.title, "two");
  });

  it("keeps organizations apart: another organization sees no draft", () => {
    const storage = memoryStorage();
    writeExpenseDraft(storage, "org-1", "u1", draft({ title: "one" }));
    assert.equal(readExpenseDraft(storage, "org-2", "u1"), null);
    assert.equal(readExpenseDraft(storage, "org-1", "u1")?.title, "one");
    assert.notEqual(expenseDraftKey("org-1"), expenseDraftKey("org-2"));
  });

  it("neither reads nor writes without an organization id", () => {
    const storage = memoryStorage();
    assert.equal(writeExpenseDraft(storage, "", "u1", draft()), false);
    assert.equal(readExpenseDraft(storage, "", "u1"), null);
    clearExpenseDraft(storage, "", "u1");
    assert.equal(storage.data.size, 0);
  });

  it("returns null when nothing is stored or the JSON is corrupt", () => {
    const storage = memoryStorage();
    assert.equal(readExpenseDraft(storage, ORG, "u1"), null);
    storage.setItem(KEY, "{not json");
    assert.equal(readExpenseDraft(storage, ORG, "u1"), null);
    storage.setItem(KEY, "[]");
    assert.equal(readExpenseDraft(storage, ORG, "u1"), null);
  });

  it("ignores malformed entries and keeps valid ones", () => {
    const storage = memoryStorage();
    storage.setItem(
      KEY,
      JSON.stringify({ bad: "nope", good: { amount: "10" } }),
    );
    assert.equal(readExpenseDraft(storage, ORG, "bad"), null);
    assert.equal(readExpenseDraft(storage, ORG, "good")?.amount, "10");
    assert.equal(readExpenseDraft(storage, ORG, "good")?.paidAll, false);
    assert.equal(readExpenseDraft(storage, ORG, "good")?.paidAmount, "");
    assert.equal(readExpenseDraft(storage, ORG, "good")?.accountId, "");
    assert.equal(readExpenseDraft(storage, ORG, "good")?.step, 0);
  });

  it("reads drafts saved under the old payer and receiver names", () => {
    // Drafts written before the rename kept payerAccountId/receiverId; the
    // reader maps them to accountId/providerId so in-progress drafts survive.
    const storage = memoryStorage();
    storage.setItem(
      KEY,
      JSON.stringify({
        legacy: {
          amount: "10",
          payerAccountId: "account-7",
          receiverId: "provider-7",
        },
      }),
    );
    const restored = readExpenseDraft(storage, ORG, "legacy");
    assert.equal(restored?.accountId, "account-7");
    assert.equal(restored?.providerId, "provider-7");
  });

  it("prefers the new field names when both are present", () => {
    const storage = memoryStorage();
    storage.setItem(
      KEY,
      JSON.stringify({
        mixed: { accountId: "new", payerAccountId: "old" },
      }),
    );
    assert.equal(readExpenseDraft(storage, ORG, "mixed")?.accountId, "new");
  });

  it("clears only one account and removes the key when it was the last", () => {
    const storage = memoryStorage();
    writeExpenseDraft(storage, ORG, "u1", draft());
    writeExpenseDraft(storage, ORG, "u2", draft());
    clearExpenseDraft(storage, ORG, "u1");
    assert.equal(readExpenseDraft(storage, ORG, "u1"), null);
    assert.notEqual(readExpenseDraft(storage, ORG, "u2"), null);
    clearExpenseDraft(storage, ORG, "u2");
    assert.equal(storage.data.has(KEY), false);
  });

  it("reports a refused write instead of throwing", () => {
    const storage: DraftStorage = {
      getItem: () => null,
      setItem: () => {
        throw new Error("quota");
      },
      removeItem: () => undefined,
    };
    assert.equal(writeExpenseDraft(storage, ORG, "u1", draft()), false);
  });

  it("keeps a small photo and drops one over the budget", () => {
    const storage = memoryStorage();
    writeExpenseDraft(
      storage,
      ORG,
      "u1",
      draft({ imageData: "data:image/png;base64,AAAA", imageSize: 3 }),
    );
    assert.equal(
      readExpenseDraft(storage, ORG, "u1")?.imageData,
      "data:image/png;base64,AAAA",
    );

    const huge = draftForStorage(
      draft({ imageData: "x".repeat(MAX_DRAFT_IMAGE_CHARS + 1) }),
    );
    assert.equal(huge.imageData, undefined);
    assert.equal(huge.amount, "250000");
  });

  it("keeps the payment fields and the paid-in-full box across a reload", () => {
    const storage = memoryStorage();
    writeExpenseDraft(
      storage,
      ORG,
      "u1",
      draft({ paidAmount: "", paidAll: true, accountId: "account-9" }),
    );
    const restored = readExpenseDraft(storage, ORG, "u1");
    assert.equal(restored?.paidAll, true);
    assert.equal(restored?.accountId, "account-9");
    assert.equal(restored?.providerId, "provider-1");
  });

  it("drops the retired pay-now/pay-later choice from stored drafts", () => {
    const storage = memoryStorage();
    storage.setItem(
      KEY,
      JSON.stringify({ u1: { amount: "10", paymentChoice: "later" } }),
    );
    const restored = readExpenseDraft(storage, ORG, "u1");
    assert.equal(restored?.amount, "10");
    assert.equal("paymentChoice" in (restored ?? {}), false);
  });

  it("writes nothing after sign-out and saves again after sign-in", () => {
    const storage = memoryStorage();
    try {
      markSignedOut();
      assert.equal(writeExpenseDraft(storage, ORG, "u1", draft()), false);
      assert.equal(storage.data.size, 0);

      clearSignedOut();
      assert.equal(writeExpenseDraft(storage, ORG, "u1", draft()), true);
      assert.notEqual(readExpenseDraft(storage, ORG, "u1"), null);
    } finally {
      clearSignedOut();
    }
  });

  it("treats a draft with no text, money or photo as empty", () => {
    assert.equal(
      isEmptyExpenseDraft(
        draft({
          amount: "",
          title: "",
          notes: "",
          dueOn: "",
          paidAmount: "",
          accountId: "",
          providerId: "",
        }),
      ),
      true,
    );
    assert.equal(isEmptyExpenseDraft(draft({ amount: "" })), false);
    assert.equal(
      isEmptyExpenseDraft(
        draft({
          amount: "",
          title: "",
          notes: "",
          dueOn: "",
          paidAmount: "5",
          accountId: "",
          providerId: "",
        }),
      ),
      false,
    );
  });
});
