import assert from "node:assert/strict";
import { describe, it } from "node:test";
import type { Transaction } from "../../../lib/store";
import { entryEditFormFrom } from "../../../lib/transaction-edit";
import { transactionEditFormSchema } from "./transaction-edit-form";

const SAMPLE_TRANSACTION = {
  id: "exp-1",
  kind: "transaction",
  title: "Dairy",
  amount: 50000,
  categoryId: "cat-1",
  categoryName: "Food",
  purchaseAt: "2026-12-01T10:00:00Z",
  dueOn: "",
  accountId: "",
  providerId: "",
  siteId: "",
  notes: "",
  version: 1,
} as unknown as Transaction;

describe("transactionEditFormSchema", () => {
  it("accepts a valid form and rejects a zero amount", () => {
    const schema = transactionEditFormSchema(SAMPLE_TRANSACTION, undefined);
    const defaults = entryEditFormFrom(SAMPLE_TRANSACTION);
    assert.equal(schema.safeParse(defaults).success, true);

    const invalid = schema.safeParse({ ...defaults, amount: "0" });
    assert.equal(invalid.success, false);
  });
});
