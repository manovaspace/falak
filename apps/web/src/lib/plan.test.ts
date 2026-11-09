import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { parseSessionPlan, planName } from "./plan";

describe("session plan", () => {
  it("reads the plan the session names and ignores anything malformed", () => {
    assert.equal(parseSessionPlan(null), null);
    assert.equal(parseSessionPlan("pro"), null);
    assert.equal(parseSessionPlan({ name_fa: "حرفه‌ای" }), null);
    assert.deepEqual(
      parseSessionPlan({ key: "pro", name_fa: " حرفه‌ای ", name_en: "Pro" }),
      { key: "pro", nameFa: "حرفه‌ای", nameEn: "Pro" },
    );
  });

  it("names the plan in the reader's language and falls back to the other", () => {
    const plan = { key: "pro", nameFa: "حرفه‌ای", nameEn: "Pro" };
    assert.equal(planName(plan, "fa"), "حرفه‌ای");
    assert.equal(planName(plan, "en"), "Pro");
    assert.equal(planName({ ...plan, nameFa: "" }, "fa"), "Pro");
    assert.equal(planName({ ...plan, nameEn: "" }, "en"), "حرفه‌ای");
    assert.equal(planName({ key: "x", nameFa: "", nameEn: "" }, "en"), null);
    assert.equal(planName(null, "fa"), null);
  });
});
