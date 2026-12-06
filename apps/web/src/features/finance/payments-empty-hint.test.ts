import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

const page = fs.readFileSync(
  path.resolve(__dirname, "FinancePaymentsPage.tsx"),
  "utf-8",
);

describe("finance payments empty hint respects record permission", () => {
  it("picks write vs read-only empty copy from canRecord", () => {
    assert.match(
      page,
      /canRecord\s*\?\s*t\("financePaymentsEmptyHint"\)\s*:\s*t\("financePaymentsEmptyHintReadOnly"\)/,
      "empty hint must not invite write when the caller cannot record",
    );
  });
});
