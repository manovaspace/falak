import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { OpsApiError } from "@falak/core/api/client";
import { refusalFromError } from "../shared/errors";
import {
  canRequestAccess,
  formatFixableBySentence,
  refusalReasonKey,
} from "./refusal";

describe("refusal helpers", () => {
  it("maps every 403 reason to its localized message key", () => {
    assert.equal(refusalReasonKey("forbidden"), "accessReasonForbidden");
    assert.equal(refusalReasonKey("scope"), "accessReasonScope");
    assert.equal(
      refusalReasonKey("module_not_enabled"),
      "accessReasonModuleNotEnabled",
    );
    assert.equal(
      refusalReasonKey("amount_limit_exceeded"),
      "accessReasonAmountLimit",
    );
    assert.equal(refusalReasonKey("period_closed"), "accessReasonPeriodClosed");
  });

  it("offers request access only for forbidden and scope with missing_permission", () => {
    assert.equal(canRequestAccess("forbidden", "finance.entries.write"), true);
    assert.equal(canRequestAccess("scope", "finance.entries.write"), true);
    assert.equal(
      canRequestAccess("amount_limit_exceeded", "finance.entries.write"),
      false,
    );
    assert.equal(canRequestAccess("forbidden", undefined), false);
  });

  it("extracts structured 403 fields from OpsApiError and hides developer", () => {
    const err = new OpsApiError(
      "forbidden",
      403,
      "req-1",
      "FORBIDDEN",
      undefined,
      "scope",
      "finance.entries.write",
      ["developer", "owner", "admin"],
    );
    const info = refusalFromError(err);
    assert.deepEqual(info, {
      reason: "scope",
      missingPermission: "finance.entries.write",
      fixableBy: ["developer", "owner", "admin"],
    });
    const sentence = formatFixableBySentence(info?.fixableBy, (k) => k, ", ");
    assert.equal(sentence, "accessFixableBy");
  });
});
