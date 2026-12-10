import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { screen, waitFor } from "@testing-library/react";
import { DialogProvider } from "../../../../components/Dialog";
import { opsApi } from "../../../../shared/api";
import {
  cleanup,
  renderWithNavigation,
  resetTestSession,
  seedTestSession,
} from "../../../../test/render";
import { ChequeBooksPage } from "./ChequeBooksPage";

describe("ChequeBooksPage", () => {
  afterEach(() => {
    cleanup();
    resetTestSession();
  });

  it("renders NotAllowed without finance.cheques.read", () => {
    seedTestSession(["finance.entries.read"]);
    renderWithNavigation(
      <DialogProvider>
        <ChequeBooksPage />
      </DialogProvider>,
      {
        pathname: "/finance/cheques/books",
      },
    );
    assert.ok(screen.getByText(/به این بخش دسترسی ندارید/));
  });

  it("renders cheque books list and hides add action for accountant", async () => {
    seedTestSession(["finance.cheques.read"]);
    const origList = opsApi.listChequeBooks.bind(opsApi);
    opsApi.listChequeBooks = async () => ({
      items: [
        {
          id: "book-1",
          money_account_id: "acc-1",
          money_account_label: "بانک ملی",
          bank_code: "melli",
          series: "AB",
          first_serial: 100001,
          last_serial: 100040,
          leaf_count: 40,
          received_on: "2026-12-01",
          status: "active",
          status_at: "2026-12-01T10:00:00Z",
          version: 1,
          created_by_subject: "sub-1",
          created_at: "2026-12-01T10:00:00Z",
          updated_at: "2026-12-01T10:00:00Z",
        },
      ],
      page: 1,
      page_size: 30,
      total: 1,
    });

    try {
      renderWithNavigation(
        <DialogProvider>
          <ChequeBooksPage />
        </DialogProvider>,
        {
          pathname: "/finance/cheques/books",
        },
      );
      await waitFor(() => {
        assert.ok(screen.getAllByText("melli").length > 0);
      });
      assert.equal(screen.queryByRole("button", { name: "ثبت دسته چک" }), null);
    } finally {
      opsApi.listChequeBooks = origList;
    }
  });
});
