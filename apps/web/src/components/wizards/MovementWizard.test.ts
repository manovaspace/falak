import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

describe("MovementWizard route corridors and UX safety", () => {
  const wizardPath = path.resolve(__dirname, "./MovementWizard.tsx");
  const content = fs.readFileSync(wizardPath, "utf-8");

  it("provides Route Corridor step for Transfer operations", () => {
    assert.ok(
      content.includes(
        'type === "transfer" ? t("routeCorridor") : t("source")',
      ),
      "Transfer must use routeCorridor title for initial route configuration",
    );
    assert.ok(
      content.includes('t("routeFrom")') && content.includes('t("routeTo")'),
      "Transfer must display both Origin and Destination selectors up front",
    );
  });

  it("supports defaultDestination in Receive flow to eliminate repetitive clicks", () => {
    assert.ok(
      content.includes('t("defaultDestination")'),
      "Receive flow must include defaultDestination banner",
    );
    assert.ok(
      content.includes("createDraftLine(defaultDestination)"),
      "Newly added draft lines must inherit default destination",
    );
  });

  it("implements non-destructive back navigation", () => {
    assert.ok(
      content.includes(
        "setStep((currentStep) => Math.max(0, currentStep - 1))",
      ),
      "goBack must retain draft quantities and allocations when stepping back",
    );
    assert.ok(
      !content.includes("setSelected([]);\n      setDrafts({});"),
      "goBack must not wipe user entered drafts",
    );
  });

  it("wraps custom reason description to prevent CSS grid blowout", () => {
    assert.ok(
      content.includes("col-span-full") &&
        content.includes('t("otherDescription")'),
      "Other reason description must span the full grid width",
    );
  });

  it("integrates useAdaptiveList for item selection with conditional search and show more", () => {
    assert.ok(
      content.includes("useAdaptiveList(candidateItems"),
      "MovementWizard must consume useAdaptiveList for candidate items",
    );
    assert.ok(
      content.includes("shouldShowSearch") &&
        content.includes("<SearchField") &&
        content.includes("searchItems"),
      "MovementWizard must conditionally render search field based on shouldShowSearch",
    );
    assert.ok(
      content.includes("hasMore") &&
        content.includes("loadMore") &&
        content.includes('t("showMore")'),
      "MovementWizard must support progressive show more button",
    );
  });

  it("uses SearchableSelect for movement line reasons", () => {
    assert.ok(
      content.includes("<SearchableSelect") && content.includes("line.reason"),
      "MovementWizard must use SearchableSelect for movement reasons",
    );
  });
});
