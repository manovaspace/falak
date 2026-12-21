import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { messages } from "../lib/i18n";
import type { Store, User } from "../lib/store";
import { opsApi } from "../shared/api";
import {
  cleanup,
  fireEvent,
  makeTestQueryClient,
  renderWithRouter,
  resetTestSession,
  screen,
  seedTestSession,
} from "../test/render";
import AppShell from "./AppShell";

const USER: User = {
  id: "u-1",
  name: { fa: "علی رضایی", en: "Ali Rezaei" },
  phone: "+989120000000",
  role: "staff",
  active: true,
};

const STORE: Store = {
  balancesVisible: false,
  canManageCatalog: false,
  users: [USER],
  reasons: [],
};

// Counts item reads: stock alerts are the only caller of listItems in this shell.
describe("AppShell stock alerts gate", () => {
  const originalListItems = opsApi.listItems.bind(opsApi);
  let itemReads = 0;

  function countItemReads() {
    itemReads = 0;
    opsApi.listItems = () => {
      itemReads += 1;
      return new Promise(() => {});
    };
  }

  function openBell(modules: ReadonlySet<string>) {
    renderWithRouter(
      <AppShell user={USER} store={STORE} modules={modules}>
        <div>child</div>
      </AppShell>,
      { queryClient: makeTestQueryClient() },
    );
    fireEvent.click(
      screen.getAllByRole("button", {
        name: messages.fa.notificationBellLabel,
      })[0] as HTMLElement,
    );
  }

  afterEach(() => {
    cleanup();
    resetTestSession();
    opsApi.listItems = originalListItems;
  });

  it("loads stock alerts when inventory is enabled and the member may read balances", async () => {
    countItemReads();
    seedTestSession(["inventory.balance.read"]);
    openBell(new Set(["inventory"]));
    assert.ok(
      await screen.findByText(messages.fa.notificationStockAlertsSection),
    );
    assert.ok(itemReads > 0);
  });

  it("never reads stock alerts without inventory.balance.read", async () => {
    countItemReads();
    seedTestSession(["movements.read.own"]);
    openBell(new Set(["inventory"]));
    await screen.findByRole("dialog");
    assert.equal(itemReads, 0);
    assert.equal(
      screen.queryByText(messages.fa.notificationStockAlertsSection),
      null,
    );
  });

  it("never reads stock alerts when the inventory module is off", async () => {
    countItemReads();
    seedTestSession(["inventory.balance.read"]);
    openBell(new Set(["finance"]));
    await screen.findByRole("dialog");
    assert.equal(itemReads, 0);
    assert.equal(
      screen.queryByText(messages.fa.notificationStockAlertsSection),
      null,
    );
  });
});
