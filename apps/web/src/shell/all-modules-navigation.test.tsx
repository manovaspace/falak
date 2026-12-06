import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { pageLabelKey } from "../lib/navigation";
import type { Store, User } from "../lib/store";
import {
  cleanup,
  renderWithProviders,
  renderWithRouter,
  screen,
} from "../test/render";
import AllModulesPage from "./AllModulesPage";
import AppShell from "./AppShell";
import { buildLauncherTiles } from "./ModuleLauncher";

const TEST_USER: User = {
  id: "u1",
  role: "admin",
  name: { fa: "مدیر", en: "Admin" },
  phone: "",
  active: true,
};

const TEST_STORE = { balancesVisible: false } as unknown as Store;

describe("All-modules home and navigation", () => {
  afterEach(() => cleanup());

  it("buildLauncherTiles does not include a workspace tile", () => {
    const tiles = buildLauncherTiles({
      currentModule: null,
      modules: [],
      t: (key) => key,
    });
    assert.ok(
      !tiles.some((t) => t.key === "workspace"),
      "buildLauncherTiles must not return workspace tile",
    );
  });

  it("pageLabelKey returns allModules for /", () => {
    assert.equal(pageLabelKey("/"), "allModules");
  });

  it("AllModulesPage leaves the heading to the shell header and shows the module count", () => {
    renderWithProviders(<AllModulesPage />);
    assert.equal(screen.queryByRole("heading", { level: 1 }), null);
    assert.ok(screen.getByText(/ماژول/));
  });

  it("AppShell top bars do not render a direct href=/me avatar link", () => {
    const { container } = renderWithRouter(
      <AppShell user={TEST_USER} store={TEST_STORE} modules={new Set()}>
        <div>content</div>
      </AppShell>,
      { pathname: "/" },
    );
    const header = container.querySelector("header");
    assert.ok(header);
    const meLinks = header.querySelectorAll('a[href="/me"]');
    assert.equal(meLinks.length, 0);
  });
});
