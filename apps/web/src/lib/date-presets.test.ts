import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  activePreset,
  addDays,
  effectiveDateRange,
  getBusinessToday,
  presetRange,
} from "./date-presets";

describe("date presets", () => {
  it("uses the Tehran business day, not the device or UTC day", () => {
    // 21:00 UTC on the 20th is already 00:30 on the 21st in Tehran (UTC+3:30).
    assert.equal(
      getBusinessToday(new Date("2026-10-20T21:00:00Z")),
      "2026-10-21",
    );
    assert.equal(
      getBusinessToday(new Date("2026-10-20T12:00:00Z")),
      "2026-10-20",
    );
  });

  it("shifts dates across month and year boundaries", () => {
    assert.equal(addDays("2026-03-01", -1), "2026-02-28");
    assert.equal(addDays("2026-01-01", -1), "2025-12-31");
    assert.equal(addDays("2026-12-31", 1), "2027-01-01");
  });

  it("builds inclusive ranges", () => {
    assert.deepEqual(presetRange("today", "2026-10-28"), {
      from: "2026-10-28",
      to: "2026-10-28",
    });
    assert.deepEqual(presetRange("yesterday", "2026-10-28"), {
      from: "2026-10-27",
      to: "2026-10-27",
    });
    assert.deepEqual(presetRange("last7", "2026-10-28"), {
      from: "2026-10-22",
      to: "2026-10-28",
    });
    assert.deepEqual(presetRange("last30", "2026-10-28"), {
      from: "2026-09-29",
      to: "2026-10-28",
    });
    assert.deepEqual(presetRange("all", "2026-10-28"), { from: "", all: true });
  });

  it("defaults to today and honours all-time", () => {
    assert.deepEqual(effectiveDateRange({ from: "" }, "2026-10-28"), {
      from: "2026-10-28",
      to: "2026-10-28",
    });
    assert.deepEqual(
      effectiveDateRange({ from: "", all: true }, "2026-10-28"),
      {
        from: "",
        all: true,
      },
    );
    assert.deepEqual(effectiveDateRange({ from: "2026-10-01" }, "2026-10-28"), {
      from: "2026-10-01",
      to: "2026-10-01",
    });
  });

  it("recognises the active preset", () => {
    const today = "2026-10-28";
    assert.equal(activePreset({ from: "" }, today), "today");
    assert.equal(activePreset(presetRange("last7", today), today), "last7");
    assert.equal(activePreset({ from: "", all: true }, today), "all");
    assert.equal(
      activePreset({ from: "2026-10-03", to: "2026-10-09" }, today),
      "custom",
    );
  });
});
