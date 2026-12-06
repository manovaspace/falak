import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { OpsApiError } from "@falak/core";
import { errorCopyKey } from "../../../shared/errors";
import {
  ADJUST_WIZARD_SERVER_ERRORS,
  adjustWizardFormDefaults,
  adjustWizardFormSchema,
  parseActualCount,
} from "./adjust-wizard-form";

describe("parseActualCount", () => {
  it("accepts zero, integers, and decimals", () => {
    assert.equal(parseActualCount("0"), 0);
    assert.equal(parseActualCount("12"), 12);
    assert.equal(parseActualCount("3.25"), 3.25);
    assert.equal(parseActualCount(" 4.5 "), 4.5);
  });

  it("rejects blank, negative, and non-finite values", () => {
    assert.equal(parseActualCount(""), null);
    assert.equal(parseActualCount("   "), null);
    assert.equal(parseActualCount("-1"), null);
    assert.equal(parseActualCount("-0.01"), null);
    assert.equal(parseActualCount("abc"), null);
    assert.equal(parseActualCount("Infinity"), null);
  });
});

describe("adjustWizardFormSchema", () => {
  it("accepts a valid location, item, and non-negative physical count", () => {
    const zeroCount = adjustWizardFormSchema.safeParse({
      location: "loc-1",
      item: "item-1",
      actual: "0",
    });
    assert.equal(zeroCount.success, true);

    const decimalCount = adjustWizardFormSchema.safeParse({
      location: "loc-1",
      item: "item-1",
      actual: "12.5",
    });
    assert.equal(decimalCount.success, true);
  });

  it("reports MessageKey issues for blank defaults and negative counts", () => {
    const emptyResult = adjustWizardFormSchema.safeParse(
      adjustWizardFormDefaults(),
    );
    assert.equal(emptyResult.success, false);
    if (!emptyResult.success) {
      const byPath = new Map(
        emptyResult.error.issues.map((issue) => [
          String(issue.path[0]),
          issue.message,
        ]),
      );
      assert.equal(byPath.get("location"), "chooseLocation");
      assert.equal(byPath.get("item"), "chooseItem");
      assert.equal(byPath.get("actual"), "actionInvalid");
    }

    const negativeResult = adjustWizardFormSchema.safeParse({
      location: "loc-1",
      item: "item-1",
      actual: "-2",
    });
    assert.equal(negativeResult.success, false);
    if (!negativeResult.success) {
      assert.equal(negativeResult.error.issues[0]?.path[0], "actual");
      assert.equal(negativeResult.error.issues[0]?.message, "actionInvalid");
    }
  });
});

describe("ADJUST_WIZARD_SERVER_ERRORS", () => {
  const refused = (status: number, code?: string) =>
    new OpsApiError("English server message", status, undefined, code);

  it("maps inventory machine codes, statuses, shared refusals, and fallback", () => {
    assert.equal(
      errorCopyKey(
        refused(409, "storage_mismatch"),
        ADJUST_WIZARD_SERVER_ERRORS,
      ),
      "storageMismatch",
    );
    assert.equal(
      errorCopyKey(
        refused(409, "insufficient_stock"),
        ADJUST_WIZARD_SERVER_ERRORS,
      ),
      "insufficientStock",
    );
    assert.equal(
      errorCopyKey(
        refused(400, "valuation_rate_invalid"),
        ADJUST_WIZARD_SERVER_ERRORS,
      ),
      "valuationRateInvalid",
    );
    assert.equal(
      errorCopyKey(
        refused(403, "subscription_suspended"),
        ADJUST_WIZARD_SERVER_ERRORS,
      ),
      "subscriptionSuspendedError",
    );
    assert.equal(
      errorCopyKey(refused(409), ADJUST_WIZARD_SERVER_ERRORS),
      "actionConflict",
    );
    assert.equal(
      errorCopyKey(refused(400), ADJUST_WIZARD_SERVER_ERRORS),
      "actionInvalid",
    );
    assert.equal(
      errorCopyKey(new Error("socket hang up"), ADJUST_WIZARD_SERVER_ERRORS),
      "actionFailedFallback",
    );
  });
});
