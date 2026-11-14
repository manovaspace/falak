import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

function read(relPath: string): string {
  const fullPath = path.resolve(__dirname, relPath);
  return fs.readFileSync(fullPath, "utf8");
}

/** Flush lists inside an EntityBrowser or bordered card must cancel their page gutter, or the card clips the row edges at phone width. */
const FLUSH_LISTS_IN_CARDS = [
  "inventory/ItemList.tsx",
  "inventory/LocationList.tsx",
  "members/MembersPage.tsx",
  "settings/AuditPage.tsx",
  "settings/RolesPage.tsx",
  "CatalogPage.tsx",
  "ActivityPage.tsx",
  "../app/(ops)/people/staff/page.tsx",
  "loading/Skeletons.tsx",
] as const;

const FLUSH_ROW_LIST = /<RowList\s+variant="flush"[^>]*>/g;
const GUTTER_CLASS = "[--page-gutter:0px]";

describe("flush RowList gutter", () => {
  for (const file of FLUSH_LISTS_IN_CARDS) {
    it(`${file} cancels the gutter on every flush RowList`, () => {
      const source = read(file);
      const tags = source.match(FLUSH_ROW_LIST) ?? [];
      assert.ok(tags.length > 0, `${file} must render a flush RowList`);
      for (const tag of tags) {
        assert.ok(
          tag.includes(GUTTER_CLASS),
          `${file}: ${tag} must carry ${GUTTER_CLASS} so the card does not clip it`,
        );
      }
    });
  }
});
