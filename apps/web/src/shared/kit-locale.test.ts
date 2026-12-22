import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

const srcRoot = path.resolve(__dirname, "..");

function read(relativePath: string) {
  return fs.readFileSync(path.resolve(srcRoot, relativePath), "utf-8");
}

describe("KitLocaleBridge", () => {
  it("is exported from kit-locale.tsx", () => {
    const source = read("shared/kit-locale.tsx");
    assert.match(source, /export function KitLocaleBridge\b/);
  });

  it("is mounted inside I18nProvider on every route that has one", () => {
    for (const file of [
      "shell/OpsFrame.tsx",
      "components/auth/LoginRouteScreen.tsx",
    ]) {
      const source = read(file);
      assert.ok(
        source.includes("<KitLocaleBridge>"),
        `${file} must mount KitLocaleBridge`,
      );
      assert.ok(
        source.indexOf("<I18nProvider>") < source.indexOf("<KitLocaleBridge>"),
        `${file} must mount KitLocaleBridge inside I18nProvider`,
      );
    }
  });

  it("date callers use the kit wheel pickers, not the experimental DatePicker", () => {
    for (const file of [
      "features/inventory/ActivityFilters.tsx",
      "components/OptionalWheelDatePicker.tsx",
    ]) {
      const source = read(file);
      assert.match(
        source,
        /import \{[^}]*\bWheelDatePicker\b[^}]*\} from "@manovaspace\/ui\/experimental";/,
        `${file} must import WheelDatePicker from the kit`,
      );
      assert.doesNotMatch(
        source,
        /\bDatePicker\b/,
        `${file} must not use DatePicker`,
      );
    }

    for (const file of [
      "features/finance/transactions/TransactionEditFields.tsx",
      "features/finance/transactions/TransactionWizardDateField.tsx",
      "features/finance/transactions/PaymentSheet.tsx",
    ]) {
      const source = read(file);
      assert.match(
        source,
        /import \{[^}]*\bWheelDateTimePicker\b[^}]*\} from "@manovaspace\/ui\/experimental";/,
        `${file} must import WheelDateTimePicker from the kit`,
      );
      assert.doesNotMatch(
        source,
        /\bDatePicker\b/,
        `${file} must not use DatePicker`,
      );
    }
  });
});
