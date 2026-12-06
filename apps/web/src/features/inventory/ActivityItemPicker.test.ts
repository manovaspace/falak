import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

const src = path.resolve(__dirname, "../..");
const read = (file: string) => fs.readFileSync(path.join(src, file), "utf-8");

function walk(dir: string): string[] {
  return fs.readdirSync(dir, { withFileTypes: true }).flatMap((entry) => {
    const full = path.join(dir, entry.name);
    if (entry.isDirectory()) return walk(full);
    return /\.(ts|tsx)$/.test(entry.name) && !/\.test\.tsx?$/.test(entry.name)
      ? [full]
      : [];
  });
}

describe("history item filter", () => {
  it("opens the shared picker sheet from the filter sheet, not a route", () => {
    const filters = read("features/inventory/ActivityFilters.tsx");
    assert.ok(
      filters.includes("onPress: onOpenItemPicker"),
      "the items row must open the picker sheet in place",
    );
    assert.ok(
      !filters.includes("router.push") && !filters.includes("itemsPickerHref"),
      "the items row must not navigate",
    );
    // The picker opens from the page's filter hook, so both files are read.
    const page = [
      read("features/inventory/ActivityPage.tsx"),
      read("features/inventory/activity/use-activity-page.ts"),
    ].join("\n");
    assert.ok(
      page.includes("<ActivityItemPicker") &&
        page.includes("setItemPickerOpen(true)"),
      "ActivityPage must mount the picker sheet",
    );
  });

  it("uses the shared EntityPicker sheet in multi-select mode with a sticky confirm", () => {
    const picker = read("features/inventory/ActivityItemPicker.tsx");
    assert.ok(
      picker.includes("EntityPickerSheet") && picker.includes("multi={{"),
      "the item picker must be the shared EntityPicker sheet in multi mode",
    );
    const shared = read("components/wizards/EntityPicker.tsx");
    assert.ok(
      shared.includes('variant="bottom"') &&
        shared.includes("footer={") &&
        shared.includes("multi.onConfirm"),
      "the shared sheet must pin the confirm button in its footer while multi-select is on",
    );
  });

  it("commits the draft only through the confirm action", () => {
    const picker = read("features/inventory/ActivityItemPicker.tsx");
    assert.ok(picker.includes("onConfirm: () => onConfirm(draft)"));
    assert.ok(
      picker.includes("setDraft(toggleSelection(draft, id))"),
      "row taps change the draft, not the filter",
    );
  });

  it("no app code links to /inventory/history/items and the route folder is gone", () => {
    const offenders = walk(src).filter((file) =>
      fs.readFileSync(file, "utf-8").includes("/inventory/history/items"),
    );
    assert.deepEqual(
      offenders.map((file) => path.relative(src, file)),
      [],
      "no app code may link to /inventory/history/items (the redirect lives in next.config.ts)",
    );
    assert.equal(
      fs.existsSync(path.join(src, "app/(ops)/inventory/history/items")),
      false,
    );
  });
});
