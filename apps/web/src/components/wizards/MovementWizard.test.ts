import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

describe("MovementWizard route corridors and UX safety", () => {
  const wizardPath = path.resolve(__dirname, "./MovementWizard.tsx");
  const content = fs.readFileSync(wizardPath, "utf-8");

  it("asks for a Transfer source first and the destination with the quantity", () => {
    assert.ok(
      content.includes('source: t("source")'),
      "Transfer must start with a single source step",
    );
    assert.ok(
      !content.includes("defaultDestination"),
      "Transfer must not pick a route-wide default destination up front",
    );
    assert.ok(
      content.includes('t("destination")'),
      "Destination must be chosen per line in the details step",
    );
  });

  it("gives each item one row per destination and rejects duplicates", () => {
    assert.ok(
      content.includes("takenDestinations(itemId)"),
      "Destination options must exclude locations already used by the item",
    );
    assert.ok(
      content.includes("new Set(destinations).size !== destinations.length"),
      "detailsValid must reject duplicate destinations for an item",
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

  it("paginates item selection at 10 per page with search above 10 items", () => {
    assert.ok(
      content.includes("useAdaptiveList(candidateItems"),
      "MovementWizard must consume useAdaptiveList for candidate items",
    );
    assert.ok(
      content.includes("threshold: 10") && content.includes("pageSize: 10"),
      "Item selection must page 10 per page and show search above 10 items",
    );
    assert.ok(
      content.includes("shouldShowSearch") &&
        content.includes("<SearchField") &&
        content.includes("searchItems"),
      "MovementWizard must conditionally render search field based on shouldShowSearch",
    );
    assert.ok(
      content.includes("<EntityPagination") &&
        content.includes("totalPages > 1") &&
        content.includes("paginatedItems"),
      "MovementWizard must render EntityPagination when items span several pages",
    );
  });

  it("advances automatically after choosing the single item of a transfer, waste or consume", () => {
    assert.ok(
      content.includes('!(current === "items" && singleItem)'),
      "Single-item selection must hide the Continue footer",
    );
    assert.ok(
      content.includes(
        "setStep((currentStep) => currentStep + 1);\n      return;",
      ),
      "Single-item toggle must advance the wizard step",
    );
  });

  it("uses SearchableSelect for movement line reasons", () => {
    assert.ok(
      content.includes("<SearchableSelect") && content.includes("line.reason"),
      "MovementWizard must use SearchableSelect for movement reasons",
    );
  });
});
