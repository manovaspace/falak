import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

describe("ExpensePaymentProgress completion meter", () => {
  const componentPath = path.resolve(__dirname, "./ExpensePaymentProgress.tsx");
  const component = fs.readFileSync(componentPath, "utf-8");

  it("labels the percentage above the bar and the hint below it in default variant", () => {
    const defaultBlock = component.slice(
      component.indexOf('return (\n    <div className={cn("grid gap-2"'),
    );
    const label = defaultBlock.indexOf("{label}");
    const bar = defaultBlock.indexOf("<Progress");
    const hint = defaultBlock.indexOf("hint &&");
    assert.ok(label !== -1 && bar !== -1 && hint !== -1, "markers missing");
    assert.ok(label < bar, "the percentage must render above the bar");
    assert.ok(bar < hint, "the outstanding-amount hint must render below it");
  });

  it("provides a compact variant with a thinner bar and single-line layout", () => {
    assert.ok(
      component.includes('variant === "compact"'),
      "must support compact variant",
    );
    assert.ok(
      component.includes("h-1.5"),
      "compact variant must use thinner bar (h-1.5)",
    );
  });

  it("exposes the meter to assistive technology through the kit Progress", () => {
    assert.ok(
      component.includes(
        'import { Progress } from "@manovaspace/ui/experimental"',
      ),
      "must use the kit Progress, which Radix renders as role=progressbar",
    );
    assert.ok(
      !component.includes('role="progressbar"'),
      "the role comes from Radix; no hand-built progressbar role",
    );
    assert.ok(component.includes("value={percent}"));
    assert.ok(component.includes("aria-label={label}"));
  });

  it("uses the brand fill while open and the success tone when settled", () => {
    assert.ok(
      component.includes(
        'complete && "[&>[data-slot=progress-indicator]]:bg-status-success"',
      ),
      "an unpaid expense keeps the kit brand fill; a settled one turns the indicator success",
    );
    assert.ok(
      component.includes(
        "[&>[data-slot=progress-indicator]]:motion-reduce:transition-none",
      ),
      "the indicator must not animate under reduced motion",
    );
  });

  it("takes its family and numerals from the design tokens", () => {
    const expensesPage = fs.readFileSync(
      path.resolve(__dirname, "./expenses/ExpenseDetailView.tsx"),
      "utf-8",
    );
    assert.ok(
      !component.includes("font-mono"),
      "amounts must not fall back to a mono family",
    );
    assert.ok(
      expensesPage.includes("hint={false}"),
      "the detail sheet already lists the remainder, so its meter omits the hint",
    );
  });
});
