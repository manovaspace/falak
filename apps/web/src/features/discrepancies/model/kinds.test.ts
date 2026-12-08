import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { messages } from "../../../lib/i18n/messages";
import {
  discrepancyKinds,
  isDiscrepancyKind,
  kindLabelKey,
  kindLabelKeys,
} from "./kinds";

const fa = messages.fa as Record<string, string>;
const en = messages.en as Record<string, string>;

describe("discrepancy kinds", () => {
  it("lists the nine kinds once each", () => {
    assert.equal(discrepancyKinds.length, 9);
    assert.equal(new Set(discrepancyKinds).size, 9);
  });

  it("maps every kind to a label key", () => {
    for (const kind of discrepancyKinds) {
      assert.equal(kindLabelKey(kind), kindLabelKeys[kind]);
    }
  });

  it("has a Persian and an English label for every kind", () => {
    for (const kind of discrepancyKinds) {
      const key = kindLabelKey(kind);
      assert.equal(typeof fa[key], "string", `fa.${key}`);
      assert.equal(typeof en[key], "string", `en.${key}`);
    }
  });

  it("accepts only the nine known kinds from the wire", () => {
    assert.equal(isDiscrepancyKind("cash_over_short"), true);
    assert.equal(isDiscrepancyKind("cash over short"), false);
    assert.equal(isDiscrepancyKind(""), false);
  });
});
