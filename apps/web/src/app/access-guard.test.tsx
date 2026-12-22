import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { messages } from "../lib/i18n";
import OpsFrame from "../shell/OpsFrame";
import {
  cleanup,
  renderWithNavigation,
  resetTestSession,
  screen,
  seedTestSession,
} from "../test/render";

describe("OpsFrame route access guard", () => {
  afterEach(() => {
    cleanup();
    resetTestSession();
  });

  it("denies access with NotAllowed and a neutral header title when permissions lack the route", () => {
    seedTestSession([], { roles: ["admin"] });
    renderWithNavigation(
      <OpsFrame>
        <div>secret-transactions-content</div>
      </OpsFrame>,
      { pathname: "/finance/transactions" },
    );

    const alert = screen.getByRole("alert");
    assert.ok(alert.textContent?.includes(messages.fa.noAccess));
    assert.equal(screen.queryByText("secret-transactions-content"), null);

    const accessHeadings = screen.getAllByRole("heading", {
      level: 1,
      name: messages.fa.accessTitle,
    });
    assert.ok(accessHeadings.length >= 1);
    assert.equal(
      screen.queryByRole("heading", {
        level: 1,
        name: messages.fa.financeTransactions,
      }),
      null,
    );
    assert.equal(
      screen.queryByRole("heading", { level: 1, name: messages.fa.balance }),
      null,
    );
  });

  it("allows a staff role when the session holds the route permission", () => {
    seedTestSession(["inventory.balance.read"], { roles: ["staff"] });
    renderWithNavigation(
      <OpsFrame>
        <div>permitted-inventory-content</div>
      </OpsFrame>,
      { pathname: "/inventory/items" },
    );

    assert.ok(screen.getByText("permitted-inventory-content"));
    assert.equal(screen.queryByText(messages.fa.noAccess), null);
  });
});
