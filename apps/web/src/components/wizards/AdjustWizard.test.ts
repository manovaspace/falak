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
});
