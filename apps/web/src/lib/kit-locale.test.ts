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
    const source = read("lib/kit-locale.tsx");
    assert.match(source, /export function KitLocaleBridge\b/);
  });

  it("is mounted inside I18nProvider on every route that has one", () => {
    for (const file of ["app/(ops)/layout.tsx", "app/(auth)/login/page.tsx"]) {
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

  it("DatePicker callers import the kit DatePicker", () => {
    for (const file of [
      "components/ActivityFilters.tsx",
      "components/receipts/ReceiptEditFields.tsx",
      "components/wizards/ReceiptWizard.tsx",
    ]) {
      const source = read(file);
      assert.ok(
        source.includes(
          'import { DatePicker } from "@manovaspace/ui/experimental";',
        ),
        `${file} must import DatePicker from the kit`,
      );
    }
  });
});
