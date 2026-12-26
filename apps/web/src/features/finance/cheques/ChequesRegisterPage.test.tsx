import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import type { Cheque } from "@falak/core/api/generated";
import { act, fireEvent, screen, waitFor } from "@testing-library/react";
import { messages } from "../../../lib/i18n";
import { opsApi } from "../../../shared/api";
import {
  cleanup,
  renderWithNavigation,
  resetTestSession,
  seedTestSession,
} from "../../../test/render";
import ChequesRegisterPage from "./ChequesRegisterPage";

function makeCheque(overrides: Partial<Cheque>): Cheque {
  return {
    allowed_actions: [],
    id: "ch-1",
    direction: "issued",
    purpose: "payment",
    serial: "100201",
    bank_code: "010",
    amount_minor_units: 0,
    currency: "IRR",
    issue_date: "2026-11-19",
    due_date: "2026-11-19",
    status: "drafted",
    status_at: "2026-11-19T08:00:00Z",
    extras: {},
    version: 1,
    created_by_subject: "sub-1",
    created_at: "2026-11-19T08:00:00Z",
    updated_at: "2026-11-19T08:00:00Z",
    ...overrides,
  };
}

describe("ChequesRegisterPage", () => {
  const origList = opsApi.listCheques.bind(opsApi);
  const origAccounts = opsApi.listMoneyAccounts.bind(opsApi);

  afterEach(() => {
    cleanup();
    resetTestSession();
    opsApi.listCheques = origList;
    opsApi.listMoneyAccounts = origAccounts;
    window.history.replaceState({}, "", "/");
  });

  it("renders NotAllowed without finance.cheques.read", () => {
    seedTestSession(["finance.entries.read"]);
    renderWithNavigation(<ChequesRegisterPage />, {
      pathname: "/finance/cheques",
    });
    assert.ok(screen.getByText(/به این بخش دسترسی ندارید/));
  });

  it("syncs the direction tab with the URL and browser back/forward", async () => {
    seedTestSession(["finance.cheques.read", "finance.cheques.write"]);
    const seenDirections: Array<string | undefined> = [];
    opsApi.listCheques = async (query) => {
      seenDirections.push(query?.direction);
      return { items: [], page: 1, page_size: 50, total: 0 };
    };
    opsApi.listMoneyAccounts = async () => [];

    window.history.replaceState({}, "", "/finance/cheques?direction=received");
    renderWithNavigation(<ChequesRegisterPage />, {
      pathname: "/finance/cheques",
      searchParams: "direction=received",
    });

    await waitFor(() => {
      assert.ok(seenDirections.includes("received"));
    });
    assert.equal(
      screen
        .getByRole("radio", { name: messages.fa.chequesTabReceived })
        .getAttribute("aria-checked"),
      "true",
    );

    fireEvent.click(
      screen.getByRole("radio", { name: messages.fa.chequesTabIssued }),
    );
    await waitFor(() => {
      assert.equal(window.location.search, "");
      assert.ok(seenDirections.includes("issued"));
    });

    fireEvent.click(
      screen.getByRole("radio", { name: messages.fa.chequesTabReceived }),
    );
    await waitFor(() => {
      assert.equal(window.location.search, "?direction=received");
    });

    window.history.replaceState({}, "", "/finance/cheques");
    act(() => {
      window.dispatchEvent(new PopStateEvent("popstate"));
    });
    await waitFor(() => {
      assert.equal(
        screen
          .getByRole("radio", { name: messages.fa.chequesTabIssued })
          .getAttribute("aria-checked"),
        "true",
      );
    });
  });

  it("gates create action on finance.cheques.write and account query on finance.accounts.read", async () => {
    seedTestSession(["finance.cheques.read"]);
    let accountsCalled = false;
    opsApi.listCheques = async () => ({
      items: [],
      page: 1,
      page_size: 50,
      total: 0,
    });
    opsApi.listMoneyAccounts = async () => {
      accountsCalled = true;
      return [];
    };

    window.history.replaceState({}, "", "/finance/cheques?direction=received");
    renderWithNavigation(<ChequesRegisterPage />, {
      pathname: "/finance/cheques",
      searchParams: "direction=received",
    });

    await waitFor(() => {
      assert.ok(
        screen.getAllByText(messages.fa.chequesEmptyReceived).length > 0,
      );
    });
    assert.equal(
      screen.queryByRole("button", { name: messages.fa.chequesNewReceived }),
      null,
    );
    assert.equal(accountsCalled, false);
  });

  it("labels blank drafted leaves and formats real cheque amounts with toman", async () => {
    seedTestSession(["finance.cheques.read"]);
    opsApi.listCheques = async () => ({
      items: [
        makeCheque({
          id: "leaf-1",
          serial: "100201",
          bank_code: "010",
          amount_minor_units: 0,
          status: "drafted",
        }),
        makeCheque({
          id: "ch-2",
          serial: "100202",
          bank_code: "010",
          payee_party_name: "تامین‌کننده نمونه",
          money_account_label: "حساب جاری",
          amount_minor_units: 250000000,
          status: "delivered",
        }),
      ],
      page: 1,
      page_size: 50,
      total: 2,
    });

    renderWithNavigation(<ChequesRegisterPage />, {
      pathname: "/finance/cheques",
    });

    await waitFor(() => {
      assert.ok(screen.getAllByText(messages.fa.chequesBlankLeaf).length > 0);
    });
    assert.ok(screen.getAllByText("۱۰۰۲۰۱").length > 0);
    assert.ok(screen.getAllByText("تامین‌کننده نمونه").length > 0);
    assert.ok(screen.getAllByText("حساب جاری").length > 0);
    assert.ok(screen.getAllByText(messages.fa.toman).length > 0);

    const searchInput = screen.getByRole("textbox", {
      name: messages.fa.chequesSearchPlaceholderCount.replace("{count}", "۲"),
    });
    assert.ok(searchInput);
  });

  it("excludes blank leaves by default on issued and includes them with ?show_blank=1", async () => {
    seedTestSession(["finance.cheques.read"]);
    const seenExcludeBlank: Array<boolean | undefined> = [];
    opsApi.listCheques = async (query) => {
      seenExcludeBlank.push(query?.exclude_blank);
      return { items: [], page: 1, page_size: 50, total: 0 };
    };

    renderWithNavigation(<ChequesRegisterPage />, {
      pathname: "/finance/cheques",
    });
    await waitFor(() => {
      assert.deepEqual(seenExcludeBlank, [true]);
    });
    cleanup();

    seenExcludeBlank.length = 0;
    window.history.replaceState({}, "", "/finance/cheques?show_blank=1");
    renderWithNavigation(<ChequesRegisterPage />, {
      pathname: "/finance/cheques",
      searchParams: "show_blank=1",
    });
    await waitFor(() => {
      assert.deepEqual(seenExcludeBlank, [undefined]);
    });
    assert.ok(screen.getByText(messages.fa.chequesShowBlankLeaves));
  });
});
