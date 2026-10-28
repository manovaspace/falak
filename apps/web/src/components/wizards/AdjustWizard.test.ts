import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

describe("AdjustWizard structure and submit button presence", () => {
  const wizardPath = path.resolve(__dirname, "./AdjustWizard.tsx");
  const content = fs.readFileSync(wizardPath, "utf-8");

  it("runs on the shared ProgressiveDialog with the three count steps", () => {
    assert.ok(
      content.includes("<ProgressiveDialog"),
      "AdjustWizard must compose the shared ProgressiveDialog",
    );
    assert.ok(
      content.includes('t("chooseLocation")') &&
        content.includes('t("chooseItem")') &&
        content.includes('t("actualCount")'),
      "AdjustWizard must include all 3 steps in its dialog steps",
    );
  });

  it("makes the count step's primary action submit the count", () => {
    assert.ok(
      content.includes("step === 2") &&
        content.includes('label: t("submit")') &&
        content.includes("onClick: submit"),
      "AdjustWizard must submit from the primary action on the last step (step 2)",
    );
  });

  it("requires an explicit Continue on the location and item steps", () => {
    assert.ok(
      content.includes("disabled: step === 0 ? !location : !item"),
      "Location and item selection must be confirmed with Continue, not on tap",
    );
  });

  it("lists items through the shared ItemPicker with stock-first as the default sort", () => {
    assert.ok(
      content.includes("<ItemPicker") &&
        content.includes("state={picker}") &&
        content.includes('sort: "stockFirst"'),
      "AdjustWizard must list items through ItemPicker, stock first by default",
    );
    assert.ok(
      content.includes("showStock") && content.includes("showCount"),
      "AdjustWizard must offer the stock and count-status filters",
    );
    assert.equal(
      content.includes("useAdaptiveList") || content.includes("<SearchField"),
      false,
      "AdjustWizard must not keep its own search or show-more list",
    );
  });

  it("shows count progress and keeps the picker place across audit-next", () => {
    assert.ok(
      content.includes('t("countProgress")') &&
        content.includes("setCountedAt"),
      "AdjustWizard must track and show how many items are counted",
    );
    assert.equal(
      content.includes("setItemQuery"),
      false,
      "Audit-next must keep the search query and filters",
    );
  });

  it("records the physical count with no variance reason and blocks negative counts", () => {
    assert.equal(content.includes("varianceReason"), false);
    assert.ok(content.includes("numericActual >= 0"));
    assert.ok(content.includes("useSubmitState"));
  });

  it("provides auditNextItem shortcut button on completion", () => {
    assert.ok(
      content.includes('t("auditNextItem")') && content.includes("action={"),
      "AdjustWizard must provide an auditNextItem action to continue auditing without leaving",
    );
  });
});

describe("LocationSelector adaptive behavior", () => {
  const wizardComponentsPath = path.resolve(
    __dirname,
    "./WizardComponents.tsx",
  );
  const content = fs.readFileSync(wizardComponentsPath, "utf-8");

  it("integrates useAdaptiveList for location selection with chunks", () => {
    assert.ok(
      content.includes("useAdaptiveList(store.locations"),
      "LocationSelector must use useAdaptiveList on store.locations",
    );
    assert.ok(
      content.includes("<SearchField") && content.includes("searchLocations"),
      "LocationSelector must always render SearchField",
    );
    assert.ok(
      content.includes("hasMore") &&
        content.includes("loadMore") &&
        content.includes('t("showMore")'),
      "LocationSelector must render show more button when hasMore is true",
    );
  });
});
