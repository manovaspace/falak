import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  accountSortFromParam,
  accountSortToApi,
  canSubmitReconcile,
  countedMinorFromDigits,
  reasonRequired,
  reconcileDifference,
  reconcileRequestBody,
  staleDaysFromParam,
} from "./money-account-reconcile";

describe("reconcile difference", () => {
  it("is zero when the counted balance matches the system balance", () => {
    const difference = reconcileDifference(5_000, 5_000);
    assert.deepEqual(difference, { minor: 0, tone: "clean" });
    assert.equal(reasonRequired(difference), false);
  });

  it("hides the reason and sends none when the difference is zero", () => {
    const difference = reconcileDifference(5_000, 5_000);
    assert.deepEqual(
      reconcileRequestBody(5_000, difference, "typed then cleared"),
      {
        counted_balance_minor: 5_000,
        reason: null,
      },
    );
  });

  it("requires a reason for a surplus and a shortage", () => {
    const surplus = reconcileDifference(6_000, 5_000);
    const shortage = reconcileDifference(4_000, 5_000);
    assert.deepEqual(surplus, { minor: 1_000, tone: "surplus" });
    assert.deepEqual(shortage, { minor: -1_000, tone: "shortage" });
    assert.equal(reasonRequired(surplus), true);
    assert.equal(reasonRequired(shortage), true);
    assert.equal(canSubmitReconcile(6_000, surplus, ""), false);
    assert.equal(canSubmitReconcile(6_000, surplus, "   "), false);
    assert.equal(canSubmitReconcile(6_000, surplus, "cash short"), true);
  });

  it("sends the trimmed reason when the difference is not zero", () => {
    const difference = reconcileDifference(4_000, 5_000);
    assert.deepEqual(
      reconcileRequestBody(4_000, difference, "  cash short  "),
      {
        counted_balance_minor: 4_000,
        reason: "cash short",
      },
    );
  });

  it("treats an empty counted field as no balance, not zero", () => {
    assert.equal(countedMinorFromDigits("", "IRR"), null);
    const difference = reconcileDifference(null, 0);
    assert.equal(difference, null);
    assert.equal(reasonRequired(difference), false);
    assert.equal(canSubmitReconcile(null, difference, ""), false);
  });

  it("converts whole toman to rials for IRR accounts", () => {
    assert.equal(countedMinorFromDigits("1250", "IRR"), 12_500);
    assert.equal(countedMinorFromDigits("1250", ""), 12_500);
    assert.equal(countedMinorFromDigits("1250", "USD"), 1250);
  });

  it("refuses an amount that is not a safe integer in minor units", () => {
    assert.equal(countedMinorFromDigits("9".repeat(20), "IRR"), null);
  });
});

describe("stale-days filter", () => {
  it("accepts only the owner's preset thresholds", () => {
    for (const days of [3, 7, 14, 30]) {
      assert.equal(staleDaysFromParam(String(days)), days);
    }
    for (const value of [
      null,
      "",
      "0",
      "1",
      "5",
      "60",
      "-7",
      "7.5",
      "abc",
      "7 ",
    ]) {
      assert.equal(staleDaysFromParam(value), undefined, `value ${value}`);
    }
  });

  it("maps only the oldest-reconciled sort to the API", () => {
    assert.equal(
      accountSortFromParam("oldest_reconciled"),
      "oldest_reconciled",
    );
    assert.equal(accountSortFromParam("last_reconciled_at"), "name");
    assert.equal(accountSortFromParam(null), "name");
    assert.equal(accountSortToApi("oldest_reconciled"), "oldest_reconciled");
    assert.equal(accountSortToApi("name"), undefined);
  });
});
