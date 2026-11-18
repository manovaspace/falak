import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

// Behaviour lives in the wizard itself; these checks pin how it is composed.
const read = (...segments: string[]) =>
  fs.readFileSync(path.resolve(__dirname, ...segments), "utf-8");

describe("ExpenseWizard composition", () => {
  const wizard = read("./ExpenseWizard.tsx");
  const components = read("./WizardComponents.tsx");

  it("runs on the shared ProgressiveDialog like the other wizards", () => {
    assert.ok(
      wizard.includes("<ProgressiveDialog") &&
        wizard.includes("stepIndex={step}"),
      "ExpenseWizard must compose ProgressiveDialog",
    );
    assert.ok(
      !wizard.includes("WizardShell"),
      "The local WizardShell must be gone once the dialog owns the frame",
    );
  });

  it("shows success inside the dialog", () => {
    assert.ok(
      wizard.includes("<SuccessContent"),
      "Completion must render in the dialog like the movement wizard",
    );
    assert.ok(
      !wizard.includes("SuccessPage"),
      "The full-page success view must not come back",
    );
  });

  it("leaves no local wizard shell behind", () => {
    for (const name of [
      "WizardShell",
      "StepProgress",
      "WizardSection",
      "WizardFooter",
    ]) {
      assert.ok(
        !components.includes(`export function ${name}`),
        `${name} must be deleted once no wizard uses it`,
      );
    }
  });
});
