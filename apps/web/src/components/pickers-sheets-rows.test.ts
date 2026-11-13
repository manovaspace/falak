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
    const picker = read("wizards/ItemPicker.tsx");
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
    const alerts = read("AlertsSheet.tsx");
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
    const actions = read("members/MemberActionsSheet.tsx");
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
    const orgs = read("org-switch-list.tsx");
    assert.ok(
      orgs.includes("<RowList"),
      "OrgSwitchList must wrap orgs in RowList",
    );
    assert.ok(orgs.includes("<Row"), "OrgSwitchList must render orgs as Row");
  });
});
