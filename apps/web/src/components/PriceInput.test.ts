import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

describe("PriceInput touch target", () => {
  const priceInputPath = path.resolve(__dirname, "./PriceInput.tsx");
  const content = fs.readFileSync(priceInputPath, "utf-8");

  it("keeps the inner input at least 44px high via min-h-11 in its base class string", () => {
    assert.ok(
      content.includes('"font-data tabular-nums text-start min-h-11"'),
      "PriceInput base class string must include min-h-11",
    );
  });
});

describe("ExpenseWizard PriceInput sizing", () => {
  const wizardPath = path.resolve(__dirname, "./wizards/ExpenseWizard.tsx");
  const content = fs.readFileSync(wizardPath, "utf-8");

  it("does not force a fixed h-10 height on PriceInput usages", () => {
    assert.ok(
      !content.includes(
        'className="h-10 text-xs sm:text-sm rounded-lg border-border bg-card',
      ),
      "ExpenseWizard PriceInput className must not contain h-10",
    );
  });
});
