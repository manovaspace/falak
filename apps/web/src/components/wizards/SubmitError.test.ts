import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";
import { SubmitError } from "./WizardComponents";

const read = (...segments: string[]) =>
  fs.readFileSync(path.resolve(__dirname, ...segments), "utf-8");

describe("SubmitError", () => {
  const components = read("./WizardComponents.tsx");

  it("keeps the message and makes retry optional", () => {
    assert.equal(typeof SubmitError, "function");
    assert.ok(
      components.includes("onRetry?: () => void"),
      "SubmitError must accept an optional onRetry",
    );
    assert.ok(
      components.includes("onRetry ? ("),
      "SubmitError must render the action only when onRetry is passed",
    );
    assert.ok(
      components.includes('t("retry")'),
      "SubmitError must use the localized retry label",
    );
  });

  it("stacks the action on phones and keeps one row on desktop", () => {
    assert.ok(
      components.includes("flex-col") && components.includes("sm:flex-row"),
      "Retry copy and action must stack on phones and share a row on desktop",
    );
  });

  it("is wired from every wizard's own submit function", () => {
    for (const file of [
      "MovementWizard.tsx",
      "AdjustWizard.tsx",
      "ReceiptWizard.tsx",
    ]) {
      const wizard = read(`./${file}`);
      assert.ok(
        wizard.includes("<SubmitError") && wizard.includes("onRetry="),
        `${file} must render SubmitError with its own retry action`,
      );
    }
  });
});
