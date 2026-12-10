import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import type { ImportBatch } from "@falak/core/api/generated";
import FinanceImportsRoute from "../../../app/(ops)/finance/imports/page";
import { messages } from "../../../lib/i18n";
import { opsApi } from "../../../shared/api";
import {
  cleanup,
  fireEvent,
  renderWithProviders,
  resetTestSession,
  screen,
  seedTestSession,
} from "../../../test/render";
import FinanceImportsPage from "./FinanceImportsPage";

const SAMPLE_BATCH: ImportBatch = {
  id: "batch-1",
  scope_kind: "account",
  account_id: "acc-1",
  site_id: null,
  source_key: "bank_statement",
  period_start: "2026-03-01",
  period_end: "2026-03-31",
  idempotency_key: "bank_statement:abc",
  status: "staged",
  line_count: 2,
  created_by: "user-1",
  created_at: "2026-04-01T10:00:00Z",
  updated_at: "2026-04-01T10:00:00Z",
  lines: [
    {
      id: "line-1",
      batch_id: "batch-1",
      source_key: "bank_statement",
      external_id: "ref:1001",
      line_no: 1,
      raw_values: {},
      mapping_result: {
        direction: "out",
        amount_minor_units: "250000",
        occurred_on: "2026-03-10",
        description: "خرید آرد",
        reference: "1001",
      },
      suggested_match: null,
      review_state: "pending",
      created_at: "2026-04-01T10:00:00Z",
    },
  ],
};

describe("finance imports page", () => {
  const origListBatches = opsApi.listImportBatches.bind(opsApi);
  const origGetBatch = opsApi.getImportBatch.bind(opsApi);
  const origListMoneyAccounts = opsApi.listMoneyAccounts.bind(opsApi);

  afterEach(() => {
    cleanup();
    resetTestSession();
    opsApi.listImportBatches = origListBatches;
    opsApi.getImportBatch = origGetBatch;
    opsApi.listMoneyAccounts = origListMoneyAccounts;
  });

  it("shows no-permission state when imports.read is missing", () => {
    seedTestSession(["finance.entries.read"]);
    renderWithProviders(<FinanceImportsPage />);
    assert.ok(screen.getByText(messages.fa.financeImportsNoPermissionTitle));
    assert.equal(
      screen.queryByRole("button", {
        name: messages.fa.financeImportsUploadAction,
      }),
      null,
    );
  });

  it("gates upload action on imports.review while rendering batches for imports.read", async () => {
    seedTestSession(["imports.read"]);
    opsApi.listImportBatches = async () => ({
      items: [SAMPLE_BATCH],
      page: 1,
      page_size: 50,
      total: 1,
    });
    opsApi.listMoneyAccounts = async () => [];

    renderWithProviders(<FinanceImportsRoute />);
    const matches = await screen.findAllByText("acc-1");
    assert.ok(matches.length > 0);
    assert.equal(
      screen.queryByRole("button", {
        name: messages.fa.financeImportsUploadAction,
      }),
      null,
    );
  });

  it("opens upload sheet when imports.review is granted and opens batch detail on click", async () => {
    seedTestSession(["imports.read", "imports.review"]);
    opsApi.listImportBatches = async () => ({
      items: [SAMPLE_BATCH],
      page: 1,
      page_size: 50,
      total: 1,
    });
    opsApi.getImportBatch = async () => SAMPLE_BATCH;
    opsApi.listMoneyAccounts = async () => [];

    renderWithProviders(<FinanceImportsPage />);
    const uploadButton = await screen.findByRole("button", {
      name: messages.fa.financeImportsUploadAction,
    });
    fireEvent.click(uploadButton);
    assert.ok(await screen.findByText(messages.fa.financeImportsUploadTitle));

    fireEvent.click(screen.getByRole("button", { name: messages.fa.cancel }));
    const rowLabels = await screen.findAllByText("acc-1");
    const firstRow = rowLabels[0];
    assert.ok(firstRow);
    fireEvent.click(firstRow);
    assert.ok(await screen.findByText("خرید آرد"));
    assert.ok(
      screen.getByRole("button", {
        name: messages.fa.financeImportsActionAccept,
      }),
    );
    assert.ok(
      screen.getByRole("button", {
        name: messages.fa.financeImportsActionMatch,
      }),
    );
    assert.ok(
      screen.getByRole("button", {
        name: messages.fa.financeImportsActionSkip,
      }),
    );
  });
});
