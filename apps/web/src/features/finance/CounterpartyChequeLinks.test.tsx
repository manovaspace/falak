import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { messages } from "../../lib/i18n";
import {
  cleanup,
  renderWithProviders,
  resetTestSession,
  screen,
  seedTestSession,
} from "../../test/render";
import { CounterpartyChequeLinks } from "./CounterpartyChequeLinks";

describe("CounterpartyChequeLinks", () => {
  afterEach(() => {
    cleanup();
    resetTestSession();
  });

  it("renders nothing when viewer lacks cheque and guarantee permissions", () => {
    seedTestSession([]);
    const { container } = renderWithProviders(
      <CounterpartyChequeLinks partyId="party-1" partyName="تامین‌کننده الف" />,
    );
    assert.equal(container.innerHTML, "");
  });

  it("shows only cheques link when viewer has finance.cheques.read", () => {
    seedTestSession(["finance.cheques.read"]);
    renderWithProviders(
      <CounterpartyChequeLinks partyId="party-1" partyName="تامین‌کننده الف" />,
    );
    const chequesLink = screen.getByRole("link", {
      name: messages.fa.partyViewCheques,
    });
    assert.equal(
      chequesLink.getAttribute("href"),
      `/finance/cheques?q=${encodeURIComponent("تامین‌کننده الف")}`,
    );
    assert.equal(
      screen.queryByRole("link", { name: messages.fa.partyViewGuarantees }),
      null,
    );
  });

  it("shows both links with encoded params when viewer has both permissions", () => {
    seedTestSession(["finance.cheques.read", "finance.guarantees.manage"]);
    renderWithProviders(
      <CounterpartyChequeLinks partyId="party-42" partyName="Acme Co" />,
    );
    assert.equal(
      screen
        .getByRole("link", { name: messages.fa.partyViewCheques })
        .getAttribute("href"),
      "/finance/cheques?q=Acme%20Co",
    );
    assert.equal(
      screen
        .getByRole("link", { name: messages.fa.partyViewGuarantees })
        .getAttribute("href"),
      "/finance/cheques/guarantees?party=party-42",
    );
  });
});
