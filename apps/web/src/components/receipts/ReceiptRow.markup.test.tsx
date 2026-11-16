import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { RowList } from "@manovaspace/ui";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { createElement } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { I18nProvider } from "../../lib/i18n";
import type { Receipt } from "../../lib/store";
import { ReceiptRow } from "./ReceiptRow";

const receipt = {
  id: "rcpt-1",
  title: "Dairy order",
  categoryId: "cat-1",
  amount: 120000,
  paid: 20000,
  remaining: 100000,
  status: "partial",
  isOverdue: false,
  payments: [],
  purchaseAt: "2026-11-01",
  uploaderSubject: "user-1",
} as unknown as Receipt;

function renderRow(overrides: Partial<Receipt> = {}) {
  return renderToStaticMarkup(
    createElement(
      QueryClientProvider,
      { client: new QueryClient() },
      createElement(
        I18nProvider,
        null,
        createElement(
          RowList,
          { variant: "flush" },
          createElement(ReceiptRow, {
            receipt: { ...receipt, ...overrides },
            selected: false,
            onOpen: () => undefined,
          }),
        ),
      ),
    ),
  );
}

describe("ReceiptRow markup", () => {
  it("renders the row as an li inside the list with a button action and no role override", () => {
    const html = renderRow();
    assert.match(html, /<ul\b[^>]*data-slot="row-list"/);
    assert.match(html, /<li\b[^>]*data-row-id="rcpt-1"/);
    assert.match(html, /<button\b[^>]*data-slot="row-action"/);
    assert.doesNotMatch(html, /role="button"/);
  });

  it("has one press target and no chevron, quick-pay or trailing control", () => {
    const html = renderRow();
    assert.equal(
      (html.match(/<button\b/g) ?? []).length,
      1,
      "the whole card must be the only button",
    );
    assert.doesNotMatch(html, /data-slot="row-chevron"/);
    assert.doesNotMatch(html, /data-slot="row-trailing"/);
    assert.doesNotMatch(html, /data-slot="row-leading"/);
  });

  it("clamps the title to two lines on its own line", () => {
    const html = renderRow();
    assert.match(html, /<p\b[^>]*line-clamp-2[^>]*>Dairy order<\/p>/);
  });

  it("shows the remaining amount only when partly paid", () => {
    assert.match(renderRow(), /مانده/);
    const paid = renderRow({
      status: "paid",
      paid: 120000,
      remaining: 0,
    } as Partial<Receipt>);
    assert.doesNotMatch(paid, /مانده/);
  });
});
