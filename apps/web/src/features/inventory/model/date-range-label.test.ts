import assert from "node:assert/strict";
import { describe, it } from "node:test";
import type { MessageKey } from "../../../lib/i18n";
import { dateRangeLabel } from "./date-range-label";

const t = (key: MessageKey) => key;

describe("dateRangeLabel", () => {
  it("shows the all-time copy for an all range", () => {
    assert.equal(
      dateRangeLabel({ from: "2026-01-15", all: true }, "en", t),
      "datePresetAll",
    );
  });

  it("shows one day when the range has no end", () => {
    assert.equal(
      dateRangeLabel({ from: "2026-01-15" }, "en", t),
      "Jan 15, 2026",
    );
  });

  it("shows one day when the end equals the start", () => {
    assert.equal(
      dateRangeLabel({ from: "2026-01-15", to: "2026-01-15" }, "en", t),
      "Jan 15, 2026",
    );
  });

  it("joins the start and end with the range word", () => {
    assert.equal(
      dateRangeLabel({ from: "2026-01-15", to: "2026-01-20" }, "en", t),
      "Jan 15, 2026 rangeTo Jan 20, 2026",
    );
  });
});
