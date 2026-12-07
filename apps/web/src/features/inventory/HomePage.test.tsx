import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { messages } from "../../lib/i18n";
import { operationTitles } from "../../lib/operations";
import type { ActionType, User } from "../../lib/store";
import {
  cleanup,
  fireEvent,
  renderWithProviders,
  resetTestSession,
  screen,
  seedTestSession,
} from "../../test/render";
import HomePage from "./HomePage";

const staffUser: User = {
  id: "u-staff",
  name: { fa: "کارمند", en: "Staff" },
  phone: "09120000001",
  role: "staff",
  active: true,
};

const supervisorUser: User = {
  id: "u-sup",
  name: { fa: "سرپرست", en: "Supervisor" },
  phone: "09120000002",
  role: "supervisor",
  active: true,
};

const adminUser: User = {
  id: "u-admin",
  name: { fa: "مدیر", en: "Admin" },
  phone: "09120000003",
  role: "admin",
  active: true,
};

describe("HomePage quick actions and navigation grid", () => {
  afterEach(() => {
    cleanup();
    resetTestSession();
  });

  it("renders 4 quick operations with 44px touch targets and invokes onAction", () => {
    seedTestSession(["inventory.receive", "inventory.write"]);
    const actions: ActionType[] = [];
    renderWithProviders(
      <HomePage user={staffUser} onAction={(action) => actions.push(action)} />,
    );

    const labels = [
      messages.fa[operationTitles.receive],
      messages.fa[operationTitles.transfer],
      messages.fa[operationTitles.consume],
      messages.fa[operationTitles.waste],
    ];
    for (const label of labels) {
      const btn = screen.getByRole("button", { name: label });
      assert.ok(btn.classList.contains("min-h-11"));
      fireEvent.click(btn);
    }

    assert.deepEqual(actions, ["receive", "transfer", "consume", "waste"]);
  });

  it("hides the adjust action without inventory.adjust and shows it when granted", () => {
    seedTestSession([
      "inventory.receive",
      "inventory.write",
      "movements.read.own",
    ]);
    renderWithProviders(<HomePage user={staffUser} onAction={() => {}} />);
    assert.equal(
      screen.queryByRole("button", { name: new RegExp(messages.fa.adjust) }),
      null,
    );
    cleanup();

    seedTestSession([
      "inventory.receive",
      "inventory.write",
      "inventory.adjust",
      "movements.read.all",
    ]);
    const supervisorActions: ActionType[] = [];
    renderWithProviders(
      <HomePage
        user={supervisorUser}
        onAction={(action) => supervisorActions.push(action)}
      />,
    );
    const supervisorAdjust = screen.getByRole("button", {
      name: new RegExp(messages.fa.adjust),
    });
    assert.ok(supervisorAdjust.classList.contains("min-h-11"));
    fireEvent.click(supervisorAdjust);
    assert.deepEqual(supervisorActions, ["adjust"]);
    cleanup();

    renderWithProviders(<HomePage user={adminUser} onAction={() => {}} />);
    assert.ok(
      screen.getByRole("button", { name: new RegExp(messages.fa.adjust) }),
    );
  });

  it("embeds ModuleHomeGrid sections from the inventory manifest", () => {
    seedTestSession(["movements.read.own"]);
    renderWithProviders(<HomePage user={staffUser} onAction={() => {}} />);

    const links = screen.getAllByRole("link");
    const hrefs = links.map((link) => link.getAttribute("href"));
    assert.ok(hrefs.includes("/inventory/history"));
    // Overview is filtered out by ModuleHomeGrid.
    assert.equal(hrefs.includes("/inventory"), false);
  });
});
