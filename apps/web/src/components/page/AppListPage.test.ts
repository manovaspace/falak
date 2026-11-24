import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

describe("AppListPage", () => {
  const content = fs.readFileSync(
    path.resolve(__dirname, "./AppListPage.tsx"),
    "utf-8",
  );
  const exportLines = content
    .split("\n")
    .filter((line) => line.startsWith("export "));

  it("exports AppListPage", () => {
    assert.ok(
      content.includes("export function AppListPage("),
      "the file must export AppListPage",
    );
  });

  it("does not export ListPage or PageAddButton", () => {
    for (const name of ["ListPage", "PageAddButton"]) {
      assert.ok(
        !exportLines.some((line) => new RegExp(`\\b${name}\\b`).test(line)),
        `the file must not export ${name}`,
      );
    }
  });

  it("renders the kit list as framed with shell inset", () => {
    assert.ok(content.includes('variant="framed"'));
    assert.ok(content.includes('inset="shell"'));
  });

  it("uses the shell frame class that sets the gutter and bottom padding variables", () => {
    assert.ok(content.includes("list-page-frame"));
    const css = fs.readFileSync(
      path.resolve(__dirname, "../../app/globals.css"),
      "utf-8",
    );
    assert.ok(css.includes(".list-page-frame"));
    assert.ok(css.includes("--list-page-gutter"));
    assert.ok(css.includes("--list-page-bottom-padding"));
  });
});
