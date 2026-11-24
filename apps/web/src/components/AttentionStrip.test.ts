import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";
import { createElement, type ReactElement } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import type { AttentionEntry } from "../lib/attention";
import { I18nProvider } from "../lib/i18n";
import AttentionStrip from "./AttentionStrip";

function render(element: ReactElement) {
  return renderToStaticMarkup(createElement(I18nProvider, null, element));
}

const entries: AttentionEntry[] = [
  {
    key: "out",
    labelKey: "outOfStockItems",
    count: 0,
    href: "/inventory/items?filter=out",
  },
  {
    key: "low",
    labelKey: "lowStockItems",
    count: 12,
    href: "/inventory/items?filter=low",
  },
  {
    key: "unpaid",
    labelKey: "unpaidExpenses",
    count: 3,
    href: "/finance/expenses?status=unpaid",
  },
];

describe("AttentionStrip", () => {
  it("renders nothing when every count is zero", () => {
    const html = render(
      createElement(AttentionStrip, {
        entries: [
          { key: "out", labelKey: "outOfStockItems", count: 0, href: "/x" },
        ],
      }),
    );
    assert.equal(html, "");
  });

  it("renders nothing when there are no entries", () => {
    assert.equal(render(createElement(AttentionStrip, { entries: [] })), "");
  });

  it("renders one tappable row per non-zero entry with its href", () => {
    const html = render(createElement(AttentionStrip, { entries }));
    const hrefs = html.match(/href="[^"]*"/g) ?? [];
    assert.deepEqual(hrefs, [
      'href="/inventory/items?filter=low"',
      'href="/finance/expenses?status=unpaid"',
    ]);
    assert.equal(html.includes('href="/inventory/items?filter=out"'), false);
  });

  it("shows counts with Persian digits on fa", () => {
    const html = render(createElement(AttentionStrip, { entries }));
    assert.ok(html.includes("۱۲"), "count 12 must render as ۱۲");
    assert.ok(html.includes("۳"), "count 3 must render as ۳");
    assert.equal(/>\d+</.test(html), false, "no Latin digits in counts");
  });

  it("uses the kit RowList with no inline style or raw colors", () => {
    const content = fs.readFileSync(
      path.resolve(__dirname, "./AttentionStrip.tsx"),
      "utf-8",
    );
    assert.equal(content.includes("style="), false);
    assert.equal(/#[0-9a-fA-F]{3,8}\b/.test(content), false);
    assert.ok(content.includes("<RowList"), "rows must use the kit RowList");
  });
});
