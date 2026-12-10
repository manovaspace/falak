import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

/**
 * Happy DOM does not load `globals.css`, and `check:ui` does not verify CSS
 * `direction` declarations or RTL arrow mirror transforms. Keep the live
 * stylesheet guards here in one place (TextField icon startAddon behaviour is
 * verified by render test in `ui.test.tsx`).
 */
describe("List components locale and direction consistency", () => {
  const homePagePath = path.resolve(
    __dirname,
    "../features/inventory/HomePage.tsx",
  );
  const homePageSource = fs.readFileSync(homePagePath, "utf-8");

  it("mirrors forward-pointing adjust-strip chevron arrows in RTL mode", () => {
    assert.ok(
      homePageSource.includes("rtl:-scale-x-100") ||
        homePageSource.includes("rtl:rotate-180"),
      "HomePage.tsx must mirror the adjust chevron in RTL",
    );
  });
});
