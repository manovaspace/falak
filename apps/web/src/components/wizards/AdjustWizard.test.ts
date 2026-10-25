import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

describe("AdjustWizard structure and submit button presence", () => {
  const wizardPath = path.resolve(__dirname, "./AdjustWizard.tsx");
  const content = fs.readFileSync(wizardPath, "utf-8");

  it("passes 3 step labels to WizardShell for step clarity", () => {
    assert.ok(
      content.includes("stepLabels={stepLabels}"),
      "AdjustWizard must pass stepLabels to WizardShell",
    );
    assert.ok(
      content.includes('t("chooseLocation")') &&
        content.includes('t("chooseItem")') &&
        content.includes('t("actualCount")'),
      "AdjustWizard must include all 3 steps in stepLabels",
    );
  });

  it("renders WizardFooter with submit button on step 2", () => {
    assert.ok(
      content.includes("step === 2") &&
        content.includes("<WizardFooter>") &&
        content.includes('{t("submit")}'),
      "AdjustWizard must render WizardFooter with submit button on the last step (step 2)",
    );
  });

  it("includes item search field in step 1 conditionally via useAdaptiveList", () => {
    assert.ok(
      content.includes("useAdaptiveList(store.items"),
      "AdjustWizard must use useAdaptiveList for items",
    );
    assert.ok(
      content.includes("shouldShowItemSearch") &&
        content.includes("<SearchField") &&
        content.includes("searchItems"),
      "AdjustWizard must conditionally render SearchField based on shouldShowItemSearch",
    );
    assert.ok(
      content.includes("hasMoreItems") &&
        content.includes("loadMoreItems") &&
        content.includes('t("showMore")'),
      "AdjustWizard must render progressive show more trigger",
    );
  });

  it("includes variance reason selector when variance occurs", () => {
    assert.ok(
      content.includes("hasVariance") &&
        content.includes('t("varianceReason")') &&
        content.includes("reasonId"),
      "AdjustWizard must support selecting a variance reason when difference exists",
    );
    assert.ok(
      content.includes("<SearchableSelect") &&
        content.includes("options={adjustReasons.map"),
      "AdjustWizard must use SearchableSelect for variance reasons",
    );
  });

  it("provides auditNextItem shortcut button on completion", () => {
    assert.ok(
      content.includes('t("auditNextItem")') &&
        content.includes("extraAction="),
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

  it("integrates useAdaptiveList for location selection with threshold and chunks", () => {
    assert.ok(
      content.includes("useAdaptiveList(store.locations"),
      "LocationSelector must use useAdaptiveList on store.locations",
    );
    assert.ok(
      content.includes("shouldShowSearch") &&
        content.includes("<SearchField") &&
        content.includes("searchLocations"),
      "LocationSelector must conditionally render SearchField",
    );
    assert.ok(
      content.includes("hasMore") &&
        content.includes("loadMore") &&
        content.includes('t("showMore")'),
      "LocationSelector must render show more button when hasMore is true",
    );
  });
});
