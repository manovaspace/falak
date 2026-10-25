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

  it("includes item search field in step 1", () => {
    assert.ok(
      content.includes("<SearchField") && content.includes("searchItems"),
      "AdjustWizard must include SearchField for filtering items",
    );
  });

  it("includes variance reason selector when variance occurs", () => {
    assert.ok(
      content.includes("hasVariance") &&
        content.includes('t("varianceReason")') &&
        content.includes("reasonId"),
      "AdjustWizard must support selecting a variance reason when difference exists",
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
