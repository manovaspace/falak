import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { messages } from "../lib/i18n";
import type { User } from "../lib/store";
import type { ModuleManifest, ModuleSection } from "../modules/types";
import {
  cleanup,
  fireEvent,
  renderWithProviders,
  screen,
  within,
} from "../test/render";
import AppDrawer, { type AppDrawerProps } from "./AppDrawer";

const TEST_USER: User = {
  id: "u1",
  role: "admin",
  name: { fa: "سارا", en: "Sara" },
  phone: "",
  active: true,
};

const TEST_MODULE: ModuleManifest = {
  key: "inventory",
  entitlement: "inventory",
  labelKey: "inventory",
  descriptionKey: "inventory",
  icon: "box",
  basePath: "/inventory",
  sections: [],
};

const TEST_SECTIONS: ModuleSection[] = [
  {
    key: "items",
    labelKey: "items",
    icon: "box",
    path: "/inventory/items",
    permission: "inventory.balance.read",
  },
  {
    key: "locations",
    labelKey: "locations",
    icon: "location",
    path: "/inventory/locations",
    permission: "inventory.balance.read",
  },
];

describe("AppDrawer", () => {
  afterEach(() => cleanup());

  it("renders a dialog sheet with a module switcher header and profile link", () => {
    let launcherOpened = false;
    let openState = true;
    const props: AppDrawerProps = {
      open: true,
      onOpenChange: (next) => {
        openState = next;
      },
      user: TEST_USER,
      currentModule: TEST_MODULE,
      sections: TEST_SECTIONS,
      onOpenLauncher: () => {
        launcherOpened = true;
      },
    };

    renderWithProviders(<AppDrawer {...props} />);
    const dialog = screen.getByRole("dialog");
    assert.ok(dialog);

    const switcher = within(dialog).getByRole("button", {
      name: new RegExp(messages.fa.switchModule),
    });
    assert.equal(switcher.getAttribute("aria-haspopup"), "dialog");
    fireEvent.click(switcher);
    assert.equal(launcherOpened, true);
    assert.equal(openState, false);

    assert.equal(
      within(dialog).queryByRole("link", { name: messages.fa.allModules }),
      null,
    );
    assert.equal(
      within(dialog).queryByRole("link", { name: messages.fa.orgTitle }),
      null,
    );

    const meLinks = dialog.querySelectorAll('a[href="/me"]');
    assert.equal(meLinks.length, 2);

    const settingsLink = within(dialog).getByRole("link", {
      name: messages.fa.settings,
    });
    assert.equal(settingsLink.getAttribute("href"), "/me");
  });

  it("renders only the current module sections in the navigation landmark", () => {
    renderWithProviders(
      <AppDrawer
        open={true}
        onOpenChange={() => {}}
        user={TEST_USER}
        currentModule={TEST_MODULE}
        sections={TEST_SECTIONS}
        onOpenLauncher={() => {}}
      />,
    );

    const nav = screen.getByRole("navigation", { name: messages.fa.menu });
    const links = within(nav).getAllByRole("link");
    assert.equal(links.length, 2);
    assert.ok(within(nav).getByRole("link", { name: messages.fa.items }));
    assert.ok(within(nav).getByRole("link", { name: messages.fa.locations }));
  });

  it("omits version info from the drawer footer and triggers logout without an organization group", () => {
    let loggedOut = false;
    renderWithProviders(
      <AppDrawer
        open={true}
        onOpenChange={() => {}}
        user={TEST_USER}
        currentModule={null}
        sections={[]}
        onOpenLauncher={() => {}}
        onLogout={() => {
          loggedOut = true;
        }}
      />,
    );

    const dialog = screen.getByRole("dialog");
    assert.equal(within(dialog).queryByText(messages.fa.orgTitle), null);
    assert.equal(within(dialog).queryByText(/نسخه/), null);

    const logoutButton = within(dialog).getByRole("button", {
      name: messages.fa.logout,
    });
    fireEvent.click(logoutButton);
    assert.equal(loggedOut, true);
  });

  it("lists permitted modules without a switch chevron on the workspace root", () => {
    renderWithProviders(
      <AppDrawer
        open={true}
        onOpenChange={() => {}}
        user={TEST_USER}
        currentModule={null}
        sections={[]}
        modules={[{ manifest: TEST_MODULE, sections: TEST_SECTIONS }]}
        tenant={{ name: messages.fa.appName }}
        onOpenLauncher={() => {}}
      />,
    );

    const dialog = screen.getByRole("dialog");
    assert.equal(
      within(dialog).queryByRole("button", {
        name: new RegExp(messages.fa.switchModule),
      }),
      null,
    );
    assert.ok(within(dialog).getByText(messages.fa.appName));
    assert.equal(within(dialog).queryByText("Falak"), null);
    const nav = within(dialog).getByRole("navigation", {
      name: messages.fa.menu,
    });
    const link = within(nav).getByRole("link", {
      name: messages.fa.inventory,
    });
    assert.equal(link.getAttribute("href"), "/inventory/items");
  });
});
