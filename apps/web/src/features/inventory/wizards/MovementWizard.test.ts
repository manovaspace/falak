import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

// Behaviour (step order, gating, drafts kept on back, submitted lines) is covered
// by lib/movements/*.test.ts. These checks only pin how the wizard is composed.
const read = (...segments: string[]) =>
  fs.readFileSync(path.resolve(__dirname, ...segments), "utf-8");

describe("MovementWizard composition", () => {
  const wizard = read("./MovementWizard.tsx");
  const movement = [
    read("./movement/SourceStep.tsx"),
    read("./movement/ItemsStep.tsx"),
    read("./movement/DetailsStep.tsx"),
    read("./movement/ReviewStep.tsx"),
  ];

  it("runs on the shared ProgressiveDialog with the flow's own step list", () => {
    assert.ok(
      wizard.includes("<ProgressiveDialog") &&
        wizard.includes("steps={dialogSteps}") &&
        wizard.includes("stepsFor(type)"),
      "MovementWizard must compose ProgressiveDialog with the flow's step list",
    );
  });

  it("delegates Continue gating and the back action to the flow reducer", () => {
    assert.ok(
      wizard.includes("canContinue(flow, flowContext)"),
      "Continue must be gated by the flow reducer's validity check",
    );
    assert.ok(
      wizard.includes('dispatch({ type: "back" })'),
      "Back must dispatch to the reducer, which keeps every draft",
    );
  });

  it("renders each step from its own component", () => {
    assert.ok(
      wizard.includes("<SourceStep") &&
        wizard.includes("<ItemsStep") &&
        wizard.includes("<DetailsStep") &&
        wizard.includes("<ReviewStep"),
      "MovementWizard must render the source, items, details and review steps",
    );
  });

  it("does not auto-advance on item selection for any movement type", () => {
    assert.ok(
      !wizard.includes("singleItem") &&
        movement.every((source) => !source.includes("singleItem")),
      "Item selection must not auto-advance for any movement type",
    );
  });

  it("selects a source and then needs Continue, rather than advancing on tap", () => {
    assert.ok(
      wizard.includes('dispatch({ type: "chooseSource", locationId })'),
      "Choosing a source must dispatch the reducer's chooseSource action",
    );
  });

  it("shows one progress segment per step and one page per selected item", () => {
    assert.ok(
      wizard.includes('progress="segments"') &&
        wizard.includes("parts:") &&
        wizard.includes("flow.detailPage"),
      "Progress must be split per step, with the details step split per item page",
    );
  });

  it("backs draft fields and server errors with useZodForm and applyServerErrors", () => {
    assert.ok(
      wizard.includes("useZodForm") &&
        wizard.includes("movementWizardFormSchema") &&
        wizard.includes("applyServerErrors") &&
        wizard.includes("MOVEMENT_WIZARD_SERVER_ERRORS"),
      "MovementWizard must validate drafts through movementWizardFormSchema and map API errors through applyServerErrors",
    );
  });
});

describe("Movement step components", () => {
  const items = read("./movement/ItemsStep.tsx");
  const details = read("./movement/DetailsStep.tsx");

  it("lists items through the shared ItemPicker with a clear-selection action", () => {
    assert.ok(
      items.includes("<ItemPicker") &&
        items.includes('t("clearSelection")') &&
        items.includes("onClear"),
      "ItemsStep must list items through ItemPicker and offer a clear action",
    );
  });

  it("gives each item one row per destination and only receive can split an item", () => {
    assert.ok(
      details.includes("detailsItemId(flow)"),
      "The details step must page one selected item at a time",
    );
    assert.ok(
      details.includes("takenDestinations(flow, itemId)"),
      "Destination options must exclude locations already used by the item",
    );
    assert.ok(
      details.includes("rules.splitsItem &&") &&
        details.includes("openLocationId(openIds, flow, item.id)"),
      "Only receive may add several locations per item, as set by the movement rules",
    );
  });

  it("uses Combobox for movement line reasons", () => {
    assert.ok(
      details.includes("<Combobox") && details.includes("line.reason"),
      "Waste reasons must be chosen with Combobox",
    );
  });

  it("wraps custom reason description to prevent CSS grid blowout", () => {
    assert.ok(
      details.includes("col-span-full") &&
        details.includes('t("otherDescription")'),
      "Other reason description must span the full grid width",
    );
  });
});
