import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";
import { entryCoreFieldErrors } from "../../../lib/entry-rules";
import { visibleExpenseSites } from "./ExpenseSiteField";

// Behaviour lives in the wizard itself; these checks pin how it is composed.
const read = (...segments: string[]) =>
  fs.readFileSync(path.resolve(__dirname, ...segments), "utf-8");

describe("ExpenseWizard composition", () => {
  // The wizard is split into the entry component, its step and picker
  // components, and the hooks and model they use. Checks read the whole set.
  const wizard = [
    "./ExpenseWizard.tsx",
    "./ExpenseWizardImageStep.tsx",
    "./ExpenseWizardFieldsStep.tsx",
    "./ExpenseWizardDetailFields.tsx",
    "./ExpenseWizardPickersSheets.tsx",
    "./use-expense-wizard-draft.ts",
    "./use-expense-wizard-fields.ts",
    "./use-expense-wizard-pickers.ts",
    "./use-expense-wizard-receipt.ts",
    "./use-expense-wizard-submit.ts",
    "../model/expense-wizard.ts",
  ]
    .map((file) => read(file))
    .join("\n");
  const components = read("../../../components/wizards/WizardComponents.tsx");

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

  it("opens category, account and provider as bottom sheets over the form", () => {
    assert.equal(
      wizard.split("<EntityPickerSheet").length - 1,
      3,
      "each picker must be an EntityPickerSheet",
    );
    assert.equal(
      wizard.includes("EntityPickerPage"),
      false,
      "pickers must not replace the form with a page",
    );
    assert.equal(
      wizard.includes("backFromPage") || wizard.includes("isPageOpen"),
      false,
      "the sheets own their back and close, so no page-state back logic remains",
    );
  });

  it("disables the paid input while paid in full is checked", () => {
    assert.ok(
      wizard.includes("disabled={paidAll}"),
      "the paid amount must be disabled while the paid-in-full box is checked",
    );
  });

  it("uses kit controls for the title and notes, not raw textarea or text input", () => {
    assert.equal(
      wizard.includes("<textarea"),
      false,
      "notes must use the kit Textarea, not a raw <textarea>",
    );
    assert.equal(
      wizard.includes('type="text"'),
      false,
      'the title must use the kit Input, not a raw type="text" input',
    );
  });

  it("keeps the back action secondary; submit is the only primary", () => {
    assert.equal(
      wizard.includes('label: t("back")'),
      false,
      "back must not be the primary action",
    );
  });

  it("persists drafts on the server and never in browser localStorage", () => {
    assert.ok(
      wizard.includes("useLatestExpenseDraft") &&
        wizard.includes("useExpenseDraftActions"),
      "ExpenseWizard must use server draft hooks",
    );
    assert.equal(
      wizard.includes("localStorage"),
      false,
      "ExpenseWizard must not read or write expense drafts in localStorage",
    );
  });

  it("mounts ExpenseSiteField and hides site controls for single-site organizations", () => {
    assert.ok(
      wizard.includes("<ExpenseSiteField"),
      "ExpenseWizard must render ExpenseSiteField",
    );
    assert.deepEqual(visibleExpenseSites([]), []);
    assert.deepEqual(
      visibleExpenseSites([{ id: "s1", name: "Main", active: true }]),
      [],
    );
    assert.deepEqual(
      visibleExpenseSites([
        { id: "s1", name: "Main", active: true },
        { id: "s2", name: "Branch", active: false },
      ]),
      [],
    );
    assert.deepEqual(
      visibleExpenseSites([
        { id: "s1", name: "Main", active: true },
        { id: "s2", name: "Branch", active: true },
      ]).map((s) => s.id),
      ["s1", "s2"],
    );
  });

  it("sends the first attachment inside createEntry and only extra ones afterwards", () => {
    assert.ok(
      wizard.includes("buildCreateEntryBody("),
      "ExpenseWizard must build JSON or multipart create payloads via buildCreateEntryBody",
    );
    assert.ok(
      wizard.includes(
        "const [firstAttachment, ...remainingAttachments] = filesToUpload;",
      ),
      "first attachment must be sent with POST /api/v1/entries",
    );
    assert.ok(
      wizard.includes("for (let idx = 0; idx < remainingAttachments.length") &&
        wizard.includes("position: idx + 1"),
      "only subsequent attachments are posted via addEntryAttachment starting at position 1",
    );
    assert.ok(
      wizard.includes("pickedFileRef.current") &&
        wizard.includes("draftActions.downloadFile("),
      "primary attachment must survive debounced draft auto-save before createEntry submits",
    );
  });

  it("blocks submit and flags attachment when category requires one and none is picked", () => {
    assert.ok(
      wizard.includes("Object.keys(coreErrors).length === 0") &&
        wizard.includes("if (!canSubmitStep2) return;") &&
        wizard.includes('t("attachmentRequiredHint")'),
      "ExpenseWizard must keep required-attachment gating and hint",
    );
    const errors = entryCoreFieldErrors(
      {
        nature: "sales",
        field_toggles: {
          counterparty: "optional",
          person: "optional",
          site: "optional",
          item_lines: "optional",
          attachment: "required",
          period: "optional",
        },
      },
      {
        hasCounterparty: false,
        hasPerson: false,
        hasSite: false,
        hasAttachment: false,
        periodFrom: "",
        periodTo: "",
        multiSite: false,
      },
    );
    assert.equal(errors.attachment, "entryCoreFieldRequired");
  });
});
