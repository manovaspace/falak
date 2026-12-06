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
      content.includes("showStock={store.balancesVisible}"),
      "AdjustWizard must offer the stock filter when balances are readable",
    );
    assert.equal(
      content.includes("showCount"),
      false,
      "The count-status filter needs session state the server cannot filter on",
    );
    assert.equal(
      content.includes("useAdaptiveList") || content.includes("<SearchInput"),
      false,
      "AdjustWizard must not keep its own search or show-more list",
    );
  });

  it("lists every item with the chosen location as stock-only, not as the row filter", () => {
    assert.match(
      content,
      /itemPickerRequest\(\s*picker,\s*\{\s*stockLocationId: location,/,
      "AdjustWizard must send the chosen location as stockLocationId so all items stay listed",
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

  it("binds fields through useZodForm and maps server failures through applyServerErrors", () => {
    assert.ok(
      content.includes("useZodForm") &&
        content.includes("adjustWizardFormSchema") &&
        content.includes("<FormValidatedField"),
      "AdjustWizard must bind fields through useZodForm and FormValidatedField",
    );
    assert.ok(
      content.includes("applyServerErrors") &&
        content.includes("ADJUST_WIZARD_SERVER_ERRORS"),
      "AdjustWizard must map API failures through applyServerErrors",
    );
  });
});

describe("LocationSelector server search and paging", () => {
  const wizardComponentsPath = path.resolve(
    __dirname,
    "../../../components/wizards/WizardComponents.tsx",
  );
  const content = fs.readFileSync(wizardComponentsPath, "utf-8");

  it("searches and pages locations on the server, not in the browser", () => {
    assert.ok(
      content.includes("useInventoryLocationsPage(") &&
        content.includes("q: query.trim()"),
      "LocationSelector must read the server page for the typed search",
    );
    assert.equal(
      content.includes("useAdaptiveList"),
      false,
      "LocationSelector must not filter a full location list in the browser",
    );
  });

  it("always renders SearchInput and pages with the shared pagination", () => {
    assert.ok(
      content.includes("<SearchInput") && content.includes("searchLocations"),
      "LocationSelector must always render SearchInput",
    );
    assert.ok(
      content.includes("<PickerPagination"),
      "LocationSelector must page through server pages",
    );
  });
});
