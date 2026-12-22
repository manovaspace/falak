import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { RowList } from "@manovaspace/ui";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { createElement } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { I18nProvider } from "../../../lib/i18n";
import type { Transaction } from "../../../lib/store";
import { TransactionRow } from "./TransactionRow";

const transaction = {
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
} as unknown as Transaction;

function renderRow(overrides: Partial<Transaction> = {}) {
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
          createElement(TransactionRow, {
            transaction: { ...transaction, ...overrides },
            onOpen: () => undefined,
          }),
        ),
      ),
    ),
  );
}

describe("TransactionRow markup", () => {
  it("renders the row as an li inside the list with a button action and no role override", () => {
    const html = renderRow();
    assert.match(html, /<ul\b[^>]*data-slot="row-list"/);
    assert.match(html, /<li\b[^>]*data-row-id="rcpt-1"/);
    assert.match(html, /<button\b[^>]*data-slot="row-action"/);
    assert.doesNotMatch(html, /role="button"/);
  });

  it("has one press target and no chevron or trailing control, with marker in leading slot", () => {
    const html = renderRow();
    assert.equal(
      (html.match(/<button\b/g) ?? []).length,
      1,
      "the whole card must be the only button",
    );
    assert.doesNotMatch(html, /data-slot="row-chevron"/);
    assert.doesNotMatch(html, /data-slot="row-trailing"/);
    assert.match(html, /<li\b[^>]*data-has-leading/);
    assert.match(
      html,
      /data-slot="row-leading"[^>]*>[\s\S]*?<svg\b[\s\S]*?<\/svg>/,
    );
  });

  it("has no interactive element nested inside an interactive element (axe nested-interactive)", () => {
    const html = renderRow();
    const interactive = /<(a|button|input|select|textarea|details|summary)\b/;
    const actions = [
      ...html.matchAll(
        /<button\b[^>]*data-slot="row-action"[^>]*>([\s\S]*?)<\/button>/g,
      ),
    ];
    assert.equal(
      actions.length,
      1,
      "the row must have exactly one action button",
    );
    const inner = actions[0]?.[1] ?? "";
    assert.doesNotMatch(
      inner,
      interactive,
      "the row action must not contain another control",
    );
    assert.doesNotMatch(
      inner,
      /tabindex="0"/,
      "the row action must not contain a focusable child",
    );
    assert.doesNotMatch(
      inner,
      /role="(button|link)"/,
      "the row action must not contain role button or link",
    );
    assert.equal(
      (html.match(/<(a|button|input|select|textarea)\b/g) ?? []).length,
      1,
      "the row must contain no interactive element outside its action button",
    );
  });

  it("renders a single-line truncated title with a shrink-0 category and no line-clamp", () => {
    const html = renderRow({ categoryNameFA: "لبنیات" });
    assert.match(html, /<span\b[^>]*min-w-0 truncate[^>]*>Dairy order<\/span>/);
    assert.match(html, /<span\b[^>]*shrink-0 truncate[^>]*>لبنیات<\/span>/);
    assert.doesNotMatch(html, /line-clamp-/);
  });

  it("isolates sign + PriceValue in dir='ltr' with semantic tone and spacing", () => {
    const outHtml = renderRow();
    assert.match(
      outHtml,
      /<span dir="ltr" class="text-destructive"><span aria-hidden="true" class="mr-0\.5">−<\/span><span data-locale-value="fa-IR" dir="ltr"/,
    );

    const inHtml = renderRow({ type: "in" });
    assert.match(
      inHtml,
      /<span dir="ltr" class="text-success-ink"><span aria-hidden="true" class="mr-0\.5">\+<\/span><span data-locale-value="fa-IR" dir="ltr"/,
    );

    const voidHtml = renderRow({ recordStatus: "void" });
    assert.match(
      voidHtml,
      /<span dir="ltr" class="line-through text-muted-foreground"><span aria-hidden="true" class="mr-0\.5">−<\/span><span data-locale-value="fa-IR" dir="ltr"/,
    );

    const transferHtml = renderRow({ type: "transfer" });
    assert.match(
      transferHtml,
      /<span dir="ltr" class="text-foreground"><span data-locale-value="fa-IR" dir="ltr"/,
    );
  });

  it("uses tighter 44px minimum height and py-1.5 padding", () => {
    const html = renderRow();
    assert.match(html, /min-h-11\b/);
    assert.match(html, /py-1\.5\b/);
  });

  it("shows the remaining amount only when partly paid", () => {
    assert.match(renderRow(), /مانده/);
    const paid = renderRow({
      status: "paid",
      paid: 120000,
      remaining: 0,
    } as Partial<Transaction>);
    assert.doesNotMatch(paid, /مانده/);
  });
});
