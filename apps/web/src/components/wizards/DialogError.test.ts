import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

// The failed submit belongs to the dialog footer: the step content stays the
// same height with or without an error, so the review summary never gets pushed
// down. These checks pin that split at the source.
const read = (...segments: string[]) =>
  fs.readFileSync(path.resolve(__dirname, ...segments), "utf-8");

const WIZARDS = [
  "../../features/inventory/wizards/MovementWizard.tsx",
  "../../features/inventory/wizards/AdjustWizard.tsx",
  "../../features/finance/expenses/ExpenseWizard.tsx",
] as const;

describe("Dialog footer errors", () => {
  it("keeps the submit error out of the step content", () => {
    for (const file of WIZARDS) {
      const wizard = read(`./${file}`);
      assert.equal(
        wizard.includes("<SubmitError"),
        false,
        `${file} must not render its own SubmitError inside the dialog content`,
      );
      assert.equal(
        wizard.includes("SubmitError"),
        false,
        `${file} must not import the retired SubmitError component`,
      );
    }
    assert.equal(
      read("./WizardComponents.tsx").includes("export function SubmitError"),
      false,
      "SubmitError must stay deleted once no wizard uses it",
    );
  });

  it("hands the message and the retry to the dialog footer", () => {
    for (const file of WIZARDS) {
      const wizard = read(`./${file}`);
      assert.ok(
        wizard.includes("error={submitState.error}"),
        `${file} must pass the submit error to ProgressiveDialog`,
      );
      assert.ok(
        wizard.includes("errorAction={{"),
        `${file} must pass a footer retry through ProgressiveDialog`,
      );
      assert.ok(
        wizard.includes('label: t("retry")') &&
          wizard.includes("pending: submitState.pending"),
        `${file} must offer the localized retry while the submit is settled`,
      );
    }
  });

  it("offers the way back to the destination from the movement footer", () => {
    const wizard = read("../../features/inventory/wizards/MovementWizard.tsx");
    assert.ok(
      wizard.includes('t("changeDestination")'),
      "A storage mismatch must offer another destination in the movement wizard",
    );
    assert.ok(
      wizard.includes("submitState.storageMismatch"),
      "The change-destination action belongs to the storage mismatch only",
    );
    assert.ok(
      wizard.includes("submitState.reset()") && wizard.includes("goBack()"),
      "Choosing another destination must clear the error and return to details",
    );
  });

  it("keeps the adjust wizard without a destination action", () => {
    assert.equal(
      read("../../features/inventory/wizards/AdjustWizard.tsx").includes(
        "changeDestination",
      ),
      false,
      "The adjust wizard has no destination, so it offers only the retry",
    );
  });
});
