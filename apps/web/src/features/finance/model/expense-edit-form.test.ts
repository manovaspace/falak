import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { entryEditFormFrom } from "../../../lib/expense-edit";
import type { Expense } from "../../../lib/store";
import { expenseEditFormSchema } from "./expense-edit-form";

const SAMPLE_EXPENSE = {
  id: "exp-1",
  kind: "expense",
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
} as unknown as Expense;

describe("expenseEditFormSchema", () => {
  it("accepts a valid form and rejects a zero amount", () => {
    const schema = expenseEditFormSchema(SAMPLE_EXPENSE, undefined);
    const defaults = entryEditFormFrom(SAMPLE_EXPENSE);
    assert.equal(schema.safeParse(defaults).success, true);

    const invalid = schema.safeParse({ ...defaults, amount: "0" });
    assert.equal(invalid.success, false);
  });
});
