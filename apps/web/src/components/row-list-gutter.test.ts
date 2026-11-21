import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

// Paths are relative to apps/web/src.
const SRC = path.resolve(__dirname, "..");
const GUTTER_CLASS = "[--page-gutter:0px]";
const FLUSH_ROW_LIST = /<RowList\s+variant="flush"[^>]*>/g;

function read(relPath: string): string {
  return fs.readFileSync(path.join(SRC, relPath), "utf8");
}

function sourceFiles(directory: string, out: string[] = []): string[] {
  for (const entry of fs.readdirSync(directory, { withFileTypes: true })) {
    const fullPath = path.join(directory, entry.name);
    if (entry.isDirectory()) {
      sourceFiles(fullPath, out);
      continue;
    }
    if (!/\.(ts|tsx)$/.test(entry.name)) continue;
    if (/\.test\.(ts|tsx)$/.test(entry.name)) continue;
    out.push(path.relative(SRC, fullPath).split(path.sep).join("/"));
  }
  return out;
}

/**
 * EntityBrowser sets --page-gutter: 0px on its body (data-slot="entity-browser-body"),
 * so a flush RowList rendered inside it is not clipped. The workaround class must not
 * be repeated there. Callers traced to an EntityBrowser body:
 * - ActivityPage: its own EntityBrowser
 * - expenses/ExpenseDirectory: child of ExpensesPage's EntityBrowser
 * - inventory/ItemList, inventory/LocationList: children of InventoryPage's EntityBrowser
 * - members/MembersPage, settings/AuditPage, settings/RolesPage, people/staff page: own EntityBrowser
 */
const ENTITY_BROWSER_LISTS = [
  "components/ActivityPage.tsx",
  "components/expenses/ExpenseDirectory.tsx",
  "components/inventory/ItemList.tsx",
  "components/inventory/LocationList.tsx",
  "components/members/MembersPage.tsx",
  "components/settings/AuditPage.tsx",
  "components/settings/RolesPage.tsx",
  "app/(ops)/people/staff/page.tsx",
] as const;

/**
 * Every other occurrence of the gutter class, with the reason it stays.
 * `count` is the exact number of occurrences in the file.
 */
const KEPT_GUTTER_SITES: Record<string, { count: number; reason: string }> = {
  "components/CatalogPage.tsx": {
    count: 1,
    reason:
      "not an EntityBrowser body: the list sits in an overflow-hidden bordered card",
  },
  "components/expenses/ExpenseCategoryDetailPage.tsx": {
    count: 1,
    reason:
      "not an EntityBrowser body: the category's expenses sit in a detail-page section",
  },
  "components/loading/Skeletons.tsx": {
    count: 1,
    reason:
      "ListPageSkeleton is a route or Suspense placeholder rendered outside any EntityBrowser",
  },
  "components/expenses/ExpenseRow.stories.tsx": {
    count: 2,
    reason:
      "Storybook decorator and render: the list is rendered without an EntityBrowser",
  },
};

describe("flush RowList gutter", () => {
  for (const file of ENTITY_BROWSER_LISTS) {
    it(`${file} renders a flush RowList without the gutter workaround`, () => {
      const source = read(file);
      const tags = source.match(FLUSH_ROW_LIST) ?? [];
      assert.ok(tags.length > 0, `${file} must render a flush RowList`);
      assert.ok(
        !source.includes(GUTTER_CLASS),
        `${file} is inside EntityBrowser, which already sets --page-gutter: 0px; remove ${GUTTER_CLASS}`,
      );
    });
  }

  it("loading/Skeletons.tsx MobileRowsSkeleton has no gutter class (EntityBrowser callers)", () => {
    const source = read("components/loading/Skeletons.tsx");
    const start = source.indexOf("export function MobileRowsSkeleton");
    const end = source.indexOf("export function ActivityRowSkeleton");
    assert.ok(
      start >= 0 && end > start,
      "MobileRowsSkeleton section not found",
    );
    const section = source.slice(start, end);
    assert.ok(
      section.match(FLUSH_ROW_LIST)?.length === 1,
      "MobileRowsSkeleton must render one flush RowList",
    );
    assert.ok(
      !section.includes(GUTTER_CLASS),
      "MobileRowsSkeleton is rendered only inside EntityBrowser callers; remove the gutter class",
    );
  });

  for (const [file, site] of Object.entries(KEPT_GUTTER_SITES)) {
    it(`${file} keeps the gutter class: ${site.reason}`, () => {
      const source = read(file);
      const occurrences = source.split(GUTTER_CLASS).length - 1;
      assert.equal(
        occurrences,
        site.count,
        `${file} must keep exactly ${site.count} gutter class(es): ${site.reason}`,
      );
      assert.ok(site.reason.length > 0, `${file} needs a reason`);
    });
  }

  it("no other source file carries the gutter workaround", () => {
    const allowed = new Set(Object.keys(KEPT_GUTTER_SITES));
    const unlisted = sourceFiles(SRC).filter(
      (rel) => !allowed.has(rel) && read(rel).includes(GUTTER_CLASS),
    );
    assert.deepEqual(
      unlisted,
      [],
      `Files with ${GUTTER_CLASS} that are not kept sites; remove the class or list the site with a reason`,
    );
  });
});
