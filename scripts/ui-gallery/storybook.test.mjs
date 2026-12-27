import assert from "node:assert/strict";
import { mkdtemp, rm, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { describe, it } from "node:test";
import { parseArgs, UsageError } from "./args.mjs";
import { readStorybookStories } from "./storybook.mjs";

describe("ui-gallery storybook args", () => {
  it("parses --storybook and --story-prefix", () => {
    const opts = parseArgs(["--storybook", "--story-prefix", "flows-"]);
    assert.equal(opts.storybook, true);
    assert.equal(opts.storyPrefix, "flows-");
  });

  it("rejects --storybook with --demo or --base", () => {
    assert.throws(() => parseArgs(["--storybook", "--demo"]), UsageError);
    assert.throws(
      () => parseArgs(["--storybook", "--base", "http://localhost:10102"]),
      UsageError,
    );
  });

  it("parses --concurrency, --settle, and --keep with bounds", () => {
    const opts = parseArgs([
      "--storybook",
      "--concurrency",
      "6",
      "--settle",
      "100",
      "--keep",
      "5",
    ]);
    assert.equal(opts.concurrency, 6);
    assert.equal(opts.settleMs, 100);
    assert.equal(opts.keep, 5);
    assert.throws(() => parseArgs(["--concurrency", "0"]), UsageError);
    assert.throws(() => parseArgs(["--concurrency", "99"]), UsageError);
    assert.throws(() => parseArgs(["--settle", "-1"]), UsageError);
  });
});

describe("readStorybookStories", () => {
  it("filters index.json stories by prefix and --routes filter", async () => {
    const dir = await mkdtemp(join(tmpdir(), "sb-gallery-"));
    try {
      await writeFile(
        join(dir, "index.json"),
        JSON.stringify({
          v: 5,
          entries: {
            "theme-foundations--tokens": {
              id: "theme-foundations--tokens",
              title: "Theme/Foundations",
              name: "Tokens",
              type: "story",
            },
            "pages-finance--expenses": {
              id: "pages-finance--expenses",
              title: "Pages/Finance",
              name: "Expenses",
              type: "story",
            },
            "pages-finance--docs": {
              id: "pages-finance--docs",
              title: "Pages/Finance",
              name: "Docs",
              type: "docs",
            },
            "pages-organdpeople--brand-settings": {
              id: "pages-organdpeople--brand-settings",
              title: "Pages/OrgAndPeople",
              name: "BrandSettings",
              type: "story",
            },
          },
        }),
      );

      const allPages = await readStorybookStories(dir);
      assert.deepEqual(
        allPages.map((s) => s.id),
        ["pages-finance--expenses", "pages-organdpeople--brand-settings"],
      );
      assert.equal(allPages[0].template, "/storybook/pages-finance--expenses");

      const financeOnly = await readStorybookStories(dir, {
        filter: "finance",
      });
      assert.deepEqual(
        financeOnly.map((s) => s.id),
        ["pages-finance--expenses"],
      );
    } finally {
      await rm(dir, { recursive: true, force: true });
    }
  });
});
