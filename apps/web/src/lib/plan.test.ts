import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { parseSessionPlan, planName, readOnlyNotice } from "./plan";

describe("session plan", () => {
  it("reads the plan the session names and ignores anything malformed", () => {
    assert.equal(parseSessionPlan(null), null);
    assert.equal(parseSessionPlan("pro"), null);
    assert.equal(parseSessionPlan({ name_fa: "حرفه‌ای" }), null);
    assert.deepEqual(
      parseSessionPlan({ key: "pro", name_fa: " حرفه‌ای ", name_en: "Pro" }),
      { key: "pro", nameFa: "حرفه‌ای", nameEn: "Pro", state: null },
    );
  });

  it("reads the subscription state and drops an unknown one", () => {
    const named = { key: "pro", name_en: "Pro" };
    assert.equal(
      parseSessionPlan({ ...named, state: "suspended" })?.state,
      "suspended",
    );
    assert.equal(
      parseSessionPlan({ ...named, state: "expired" })?.state,
      "expired",
    );
    assert.equal(
      parseSessionPlan({ ...named, state: "trial" })?.state,
      "trial",
    );
    assert.equal(parseSessionPlan({ ...named, state: "paused" })?.state, null);
    assert.equal(parseSessionPlan(named)?.state, null);
  });

  it("shows the read-only notice only for suspended or expired plans", () => {
    const base = { key: "pro", nameFa: "حرفه‌ای", nameEn: "Pro" };
    assert.equal(readOnlyNotice({ ...base, state: "suspended" }), "suspended");
    assert.equal(readOnlyNotice({ ...base, state: "expired" }), "expired");
    assert.equal(readOnlyNotice({ ...base, state: "active" }), null);
    assert.equal(readOnlyNotice({ ...base, state: "trial" }), null);
    assert.equal(readOnlyNotice({ ...base, state: null }), null);
    assert.equal(readOnlyNotice(null), null);
    assert.equal(readOnlyNotice(undefined), null);
  });

  it("names the plan in the reader's language and falls back to the other", () => {
    const plan = { key: "pro", nameFa: "حرفه‌ای", nameEn: "Pro", state: null };
    assert.equal(planName(plan, "fa"), "حرفه‌ای");
    assert.equal(planName(plan, "en"), "Pro");
    assert.equal(planName({ ...plan, nameFa: "" }, "fa"), "Pro");
    assert.equal(planName({ ...plan, nameEn: "" }, "en"), "حرفه‌ای");
    assert.equal(
      planName({ key: "x", nameFa: "", nameEn: "", state: null }, "en"),
      null,
    );
    assert.equal(planName(null, "fa"), null);
  });
});
