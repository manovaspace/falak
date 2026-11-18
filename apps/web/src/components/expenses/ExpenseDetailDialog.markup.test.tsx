import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { Dialog } from "@manovaspace/ui";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { createElement } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { I18nProvider } from "../../lib/i18n";
import type { Expense } from "../../lib/store";
import { ExpenseDialogBody } from "./ExpenseDetailDialog";

const expense = {
  id: "rcpt-1",
  version: 1,
  title: "Dairy order",
  categoryId: "cat-1",
  amount: 120000,
  paid: 20000,
  remaining: 100000,
  status: "open",
  isOverdue: false,
  payments: [],
  purchaseAt: "2026-11-01T08:00:00.000Z",
  uploaderSubject: "user-1",
} as unknown as Expense;

function renderBody(canRecord: boolean) {
  // The Dialog root gives DialogTitle its context; the portal is not rendered on the server.
  return renderToStaticMarkup(
    createElement(
      QueryClientProvider,
      { client: new QueryClient() },
      createElement(
        I18nProvider,
        null,
        createElement(
          Dialog,
          { open: true },
          createElement(ExpenseDialogBody, {
            expense,
            categoryName: "Fruit",
            uploaderName: "Ali",
            canRecord,
            canEdit: true,
            canReadHistory: true,
            canRestore: true,
            detailStatus: "ready",
            onClose: () => undefined,
            onRetryDetail: () => undefined,
            onRecordPayment: () => undefined,
            onVoid: () => undefined,
          }),
        ),
      ),
    ),
  );
}

// Close label in either catalog language.
const CLOSE_LABEL = /aria-label="(?:بستن|Close)"/g;
const CLOSE_TEXT = />(?:بستن|Close)</;

describe("ExpenseDetailDialog markup", () => {
  it("renders exactly one close control, the header X", () => {
    const html = renderBody(true);
    assert.equal(html.match(CLOSE_LABEL)?.length ?? 0, 1);
  });

  it("has no footer close button", () => {
    const html = renderBody(true);
    assert.doesNotMatch(html, CLOSE_TEXT);
  });

  it("shows no back control on the detail view", () => {
    const html = renderBody(true);
    assert.doesNotMatch(html, /aria-label="(?:بازگشت|Back)"/);
  });

  it("keeps the record-payment action in the footer when payment is allowed", () => {
    const html = renderBody(true);
    assert.match(html, /border-t border-border bg-card/);
  });

  it("drops the footer when the user cannot record payments", () => {
    const html = renderBody(false);
    assert.doesNotMatch(html, /border-t border-border bg-card/);
  });
});
