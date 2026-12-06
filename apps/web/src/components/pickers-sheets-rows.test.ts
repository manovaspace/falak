import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

function read(relPath: string): string {
  const fullPath = path.resolve(__dirname, relPath);
  return fs.readFileSync(fullPath, "utf8");
}

describe("pickers and sheets row migration", () => {
  it("uses Row in WizardComponents ItemSelectCard", () => {
    const wizards = read("wizards/WizardComponents.tsx");
    assert.ok(wizards.includes("<Row"), "ItemSelectCard must render a Row");
    assert.ok(
      !wizards.includes(
        'className={selected ? "entity-card selectable is-selected" : "entity-card selectable"}',
      ),
      "ItemSelectCard must not use legacy entity-card selectable classes",
    );
  });

  it("uses RowList and Row in ItemPicker", () => {
    const picker = read("../features/inventory/wizards/ItemPicker.tsx");
    assert.ok(
      picker.includes("<RowList"),
      "ItemPicker must wrap items in RowList",
    );
    assert.ok(
      !picker.includes('className="entity-list selection-list"'),
      "ItemPicker must not use legacy entity-list div wrapper",
    );
  });

  it("uses RowList and Row in AlertsSheet", () => {
    const alerts = read("../shell/AlertsSheet.tsx");
    assert.ok(
      alerts.includes("<RowList"),
      "AlertsSheet must wrap alerts in RowList",
    );
    assert.ok(
      alerts.includes("<Row"),
      "AlertsSheet must render alert options as Row",
    );
    assert.ok(
      !alerts.includes('className="sheet-option"'),
      "AlertsSheet must not use legacy sheet-option buttons",
    );
  });

  it("uses RowList and Row in MemberActionsSheet", () => {
    const actions = read("../features/org/members/MemberActionsSheet.tsx");
    assert.ok(
      actions.includes("<RowList"),
      "MemberActionsSheet must wrap actions in RowList",
    );
    assert.ok(
      actions.includes("<Row"),
      "MemberActionsSheet must render actions as Row",
    );
    assert.ok(
      !actions.includes('className="sheet-option'),
      "MemberActionsSheet must not use legacy sheet-option buttons",
    );
  });

  it("uses RowList and Row in OrgSwitchList", () => {
    const orgs = read("../shell/org-switch-list.tsx");
    assert.ok(
      orgs.includes("<RowList"),
      "OrgSwitchList must wrap orgs in RowList",
    );
    assert.ok(orgs.includes("<Row"), "OrgSwitchList must render orgs as Row");
  });

  it("EntityPicker is a bottom sheet of RowList and Row, shared by the wizard and the edit form", () => {
    const picker = read("wizards/EntityPicker.tsx");
    assert.ok(
      picker.includes('variant="bottom"'),
      "EntityPickerSheet must rise at content height like the date picker, not full screen",
    );
    assert.ok(
      picker.includes("<RowList") && picker.includes("<Row"),
      "EntityPickerSheet must render options as RowList and Row",
    );
    assert.ok(
      !picker.includes('className="sheet-option"'),
      "EntityPickerSheet must not use legacy sheet-option buttons",
    );
    const edit = read("../features/finance/expenses/ExpenseEditFields.tsx");
    assert.ok(
      edit.includes("EntityPickerSheet") && !edit.includes("EntityPickerPage"),
      "the edit form must use the same picker sheet",
    );
  });

  it("EntityPicker error state offers a Retry action wired to onRetry", () => {
    const picker = read("wizards/EntityPicker.tsx");
    assert.ok(
      picker.includes("onRetry"),
      "EntityPickerSheet must accept an onRetry prop",
    );
    assert.ok(
      picker.includes('t("retry")'),
      'EntityPickerSheet must label the Retry action with t("retry")',
    );
  });

  it("the wizard and the edit form pass onRetry to all three picker sheets", () => {
    const wizard = read(
      "../features/finance/expenses/ExpenseWizardPickersSheets.tsx",
    );
    const editFields = read(
      "../features/finance/expenses/ExpenseEditFields.tsx",
    );
    assert.equal(
      wizard.split("onRetry=").length - 1,
      3,
      "ExpenseWizard pickers must pass onRetry= to exactly three EntityPickerSheet usages",
    );
    assert.equal(
      editFields.split("onRetry=").length - 1,
      3,
      "ExpenseEditFields must pass onRetry= to exactly three EntityPickerSheet usages",
    );
  });
});
