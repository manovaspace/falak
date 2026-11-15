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
  status: "open",
  isOverdue: false,
  payments: [],
  purchaseAt: "2026-11-01",
  uploaderSubject: "user-1",
} as unknown as Receipt;

function renderRow(canRecord: boolean) {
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
            receipt,
            selected: false,
            canRecord,
            onOpen: () => undefined,
            onQuickPayment: () => undefined,
          }),
        ),
      ),
    ),
  );
}

describe("ReceiptRow markup", () => {
  it("renders the row as an li inside the list with a button action and no role override", () => {
    const html = renderRow(true);
    assert.match(html, /<ul\b[^>]*data-slot="row-list"/);
    assert.match(html, /<li\b[^>]*data-row-id="rcpt-1"/);
    assert.match(html, /<button\b[^>]*data-slot="row-action"/);
    assert.doesNotMatch(html, /role="button"/);
  });

  it("keeps the quick-pay control outside the row action", () => {
    const html = renderRow(true);
    const actionMatch = html.match(
      /<button\b[^>]*data-slot="row-action"[\s\S]*?<\/button>/,
    );
    assert.ok(actionMatch, "row action button must render");
    assert.equal(
      (actionMatch[0].match(/<button\b/g) ?? []).length,
      1,
      "quick-pay must not be nested inside the row action",
    );
    assert.match(html, /data-slot="row-trailing"[\s\S]*<button\b/);
  });
});
