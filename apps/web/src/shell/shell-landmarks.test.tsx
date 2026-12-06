import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { AuthShell } from "../components/auth/AuthShell";
import LanguageSettings from "../components/LanguageSettings";
import { messages } from "../lib/i18n";
import type { Store, User } from "../lib/store";
import type { ModuleManifest, ModuleSection } from "../modules/types";
import {
  cleanup,
  renderWithProviders,
  renderWithRouter,
  screen,
  within,
} from "../test/render";
import AllModulesPage from "./AllModulesPage";
import AppDrawer from "./AppDrawer";
import AppShell from "./AppShell";

const TEST_USER: User = {
  id: "u1",
  role: "admin",
  name: { fa: "", en: "" },
  phone: "",
  active: true,
};

const TEST_STORE = { balancesVisible: false } as unknown as Store;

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
];

describe("shell landmarks and navigation", () => {
  afterEach(() => cleanup());

  it("names navigation landmarks in drawer and shell breadcrumbs", () => {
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
    const drawerNav = screen.getByRole("navigation", {
      name: messages.fa.menu,
    });
    const sectionLink = within(drawerNav).getByRole("link", {
      name: messages.fa.items,
    });
    assert.ok(sectionLink.querySelector("svg"));
    cleanup();

    renderWithRouter(
      <AppShell
        user={TEST_USER}
        store={TEST_STORE}
        modules={new Set(["inventory"])}
      >
        <div>body</div>
      </AppShell>,
      { pathname: "/inventory/history/123" },
    );
    assert.ok(
      screen.getByRole("navigation", { name: messages.fa.breadcrumbNav }),
    );
  });

  it("shows the user icon instead of an initial when the account has no name", async () => {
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
    const dialog = screen.getByRole("dialog");
    const meLink = dialog.querySelector('a[href="/me"]');
    assert.ok(meLink?.querySelector("svg"));
  });
});

describe("all modules and sign-in headings", () => {
  afterEach(() => cleanup());

  it("leaves the all-modules heading to the shell header", () => {
    renderWithProviders(<AllModulesPage />);
    assert.equal(screen.queryByRole("heading", { level: 1 }), null);
    assert.equal(screen.queryByRole("heading", { level: 2 }), null);
  });

  it("renders the sign-in welcome title as an h1", () => {
    renderWithProviders(
      <AuthShell tenant={null} title={messages.fa.loginTitle}>
        <div>form</div>
      </AuthShell>,
    );
    const heading = screen.getByRole("heading", { level: 1 });
    assert.equal(heading.textContent, messages.fa.loginTitle);
  });
});

describe("language settings copy", () => {
  afterEach(() => cleanup());

  it("labels English without beta and omits the Persian-screen note", () => {
    renderWithProviders(<LanguageSettings />);
    assert.ok(screen.getByText(messages.fa.languageEnglish));
    assert.equal(Object.hasOwn(messages.fa, "languageEnglishBeta"), false);
    assert.equal(Object.hasOwn(messages.fa, "languageHint"), false);
  });
});
