import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { Button } from "@manovaspace/ui";
import { useState } from "react";
import { type MessageKey, messages } from "../lib/i18n";
import finance from "../modules/finance/manifest";
import inventory from "../modules/inventory/manifest";
import org from "../modules/org/manifest";
import {
  cleanup,
  fireEvent,
  renderWithProviders,
  screen,
  within,
} from "../test/render";
import ModuleLauncher, {
  buildLauncherTiles,
  filterLauncherTiles,
  type ModuleLauncherProps,
} from "./ModuleLauncher";

const SAMPLE_MODULES = [
  { manifest: inventory, sections: inventory.sections },
  { manifest: finance, sections: finance.sections },
];

const SAMPLE_ORG = {
  manifest: org,
  sections: org.sections,
};

function mockMatchMedia(desktop: boolean) {
  const original = window.matchMedia;
  window.matchMedia = ((query: string) => ({
    matches: query.includes("min-width: 1024px") ? desktop : false,
    media: query,
    onchange: null,
    addListener: () => {},
    removeListener: () => {},
    addEventListener: () => {},
    removeEventListener: () => {},
    dispatchEvent: () => false,
  })) as typeof window.matchMedia;
  return () => {
    window.matchMedia = original;
  };
}

function LauncherReopenHarness({
  onOpenChanges,
}: {
  onOpenChanges: (next: boolean) => void;
}) {
  const [open, setOpen] = useState(true);
  return (
    <>
      <Button type="button" onClick={() => setOpen(true)}>
        Reopen launcher
      </Button>
      <ModuleLauncher
        open={open}
        onOpenChange={(next) => {
          onOpenChanges(next);
          setOpen(next);
        }}
        currentModule={null}
        modules={SAMPLE_MODULES}
      />
    </>
  );
}

describe("ModuleLauncher rendered behaviour", () => {
  let restoreMatchMedia: (() => void) | null = null;

  afterEach(() => {
    restoreMatchMedia?.();
    restoreMatchMedia = null;
    cleanup();
  });

  it("renders nothing when closed", () => {
    renderWithProviders(
      <ModuleLauncher
        open={false}
        onOpenChange={() => {}}
        currentModule={null}
        modules={SAMPLE_MODULES}
        organization={SAMPLE_ORG}
      />,
    );
    assert.equal(screen.queryByRole("dialog"), null);
  });

  it("renders links for permitted modules and organization and marks the active module", () => {
    const props: ModuleLauncherProps = {
      open: true,
      onOpenChange: () => {},
      currentModule: inventory,
      modules: SAMPLE_MODULES,
      organization: SAMPLE_ORG,
    };

    renderWithProviders(<ModuleLauncher {...props} />);

    const dialog = screen.getByRole("dialog", { name: messages.fa.allModules });
    const nav = within(dialog).getByRole("navigation", {
      name: messages.fa.allModules,
    });
    const links = within(nav).getAllByRole("link");
    assert.equal(links.length, 3);

    const inventoryLink = within(nav).getByRole("link", {
      name: messages.fa[inventory.labelKey],
    });
    const financeLink = within(nav).getByRole("link", {
      name: messages.fa[finance.labelKey],
    });
    const orgLink = within(nav).getByRole("link", {
      name: messages.fa[org.labelKey],
    });

    assert.equal(inventoryLink.getAttribute("href"), "/inventory");
    assert.equal(financeLink.getAttribute("href"), "/finance");
    assert.equal(orgLink.getAttribute("href"), "/org/members");

    assert.equal(inventoryLink.getAttribute("aria-current"), "page");
    assert.equal(financeLink.getAttribute("aria-current"), null);
    assert.equal(orgLink.getAttribute("aria-current"), null);

    for (const link of links) {
      assert.ok(
        link.classList.contains("min-h-11") &&
          link.classList.contains("min-w-11"),
        "Launcher tiles must maintain 44px minimum touch target classes",
      );
    }
  });

  it("uses modal sheet and auto-focuses search on desktop, and full sheet without auto-focus on mobile", () => {
    restoreMatchMedia = mockMatchMedia(true);
    renderWithProviders(
      <ModuleLauncher
        open={true}
        onOpenChange={() => {}}
        currentModule={null}
        modules={SAMPLE_MODULES}
      />,
    );

    const desktopDialog = screen.getByRole("dialog", {
      name: messages.fa.allModules,
    });
    assert.equal(desktopDialog.getAttribute("data-slot"), "dialog-content");
    const desktopSearch = within(desktopDialog).getByRole("searchbox", {
      name: messages.fa.searchModules,
    });
    assert.equal(document.activeElement, desktopSearch);

    cleanup();
    restoreMatchMedia();

    restoreMatchMedia = mockMatchMedia(false);
    renderWithProviders(
      <ModuleLauncher
        open={true}
        onOpenChange={() => {}}
        currentModule={null}
        modules={SAMPLE_MODULES}
      />,
    );

    const mobileDialog = screen.getByRole("dialog", {
      name: messages.fa.allModules,
    });
    assert.equal(mobileDialog.getAttribute("data-slot"), "sheet-content");
    const mobileSearch = within(mobileDialog).getByRole("searchbox", {
      name: messages.fa.searchModules,
    });
    assert.notEqual(document.activeElement, mobileSearch);
  });

  it("applies locale direction and labels for fa (RTL) and en (LTR)", () => {
    renderWithProviders(
      <ModuleLauncher
        open={true}
        onOpenChange={() => {}}
        currentModule={null}
        modules={SAMPLE_MODULES}
      />,
      { locale: "fa" },
    );
    const faDialog = screen.getByRole("dialog", {
      name: messages.fa.allModules,
    });
    assert.equal(
      faDialog.closest("[dir]")?.getAttribute("dir") ??
        document.documentElement.getAttribute("dir"),
      "rtl",
    );

    cleanup();

    renderWithProviders(
      <ModuleLauncher
        open={true}
        onOpenChange={() => {}}
        currentModule={null}
        modules={SAMPLE_MODULES}
      />,
      { locale: "en" },
    );
    const enDialog = screen.getByRole("dialog", {
      name: messages.en.allModules,
    });
    assert.ok(
      within(enDialog).getByRole("link", {
        name: messages.en[inventory.labelKey],
      }),
    );
    assert.equal(
      enDialog.closest("[dir]")?.getAttribute("dir") ??
        document.documentElement.getAttribute("dir"),
      "ltr",
    );
  });

  it("filters tiles, announces results, clears on Escape, and shows empty state", () => {
    renderWithProviders(
      <ModuleLauncher
        open={true}
        onOpenChange={() => {}}
        currentModule={null}
        modules={SAMPLE_MODULES}
        organization={SAMPLE_ORG}
      />,
    );

    const dialog = screen.getByRole("dialog", { name: messages.fa.allModules });
    const search = within(dialog).getByRole("searchbox", {
      name: messages.fa.searchModules,
    });

    fireEvent.change(search, {
      target: { value: messages.fa[inventory.labelKey] },
    });

    const filteredLinks = within(dialog).getAllByRole("link");
    assert.equal(filteredLinks.length, 1);
    assert.equal(filteredLinks[0]?.getAttribute("href"), "/inventory");

    // Pressing Escape clears the search query and restores all module links
    fireEvent.keyDown(search, { key: "Escape" });
    assert.equal((search as HTMLInputElement).value, "");
    assert.equal(within(dialog).getAllByRole("link").length, 3);

    // Non-matching query shows empty status message
    fireEvent.change(search, { target: { value: "nonexistent-query-xyz" } });
    assert.equal(within(dialog).queryAllByRole("link").length, 0);
    const statuses = within(dialog).getAllByRole("status");
    assert.ok(
      statuses.some((el) =>
        el.textContent?.includes(messages.fa.noModulesMatch),
      ),
    );
    assert.ok(within(dialog).getByText(messages.fa.noModulesMatchHint));
  });

  it("closes when a tile link or close button is clicked and resets search on reopen", () => {
    const openChanges: boolean[] = [];

    renderWithProviders(
      <LauncherReopenHarness
        onOpenChanges={(next) => openChanges.push(next)}
      />,
    );

    const dialog = screen.getByRole("dialog", { name: messages.fa.allModules });
    const search = within(dialog).getByRole("searchbox", {
      name: messages.fa.searchModules,
    });
    fireEvent.change(search, {
      target: { value: messages.fa[inventory.labelKey] },
    });

    fireEvent.click(
      within(dialog).getByRole("link", {
        name: messages.fa[inventory.labelKey],
      }),
    );
    assert.deepEqual(openChanges, [false]);

    fireEvent.click(screen.getByRole("button", { name: "Reopen launcher" }));
    const reopenedDialog = screen.getByRole("dialog", {
      name: messages.fa.allModules,
    });
    const reopenedSearch = within(reopenedDialog).getByRole("searchbox", {
      name: messages.fa.searchModules,
    }) as HTMLInputElement;
    assert.equal(reopenedSearch.value, "");

    fireEvent.click(
      within(reopenedDialog).getByRole("button", { name: messages.fa.close }),
    );
    assert.deepEqual(openChanges, [false, false]);
  });
});

describe("ModuleLauncher tile building and filtering logic", () => {
  const t = (key: MessageKey) => messages.fa[key] ?? key;

  it("renders tiles for each permitted module and organization", () => {
    const tiles = buildLauncherTiles({
      currentModule: inventory,
      modules: SAMPLE_MODULES,
      organization: SAMPLE_ORG,
      t,
    });

    assert.equal(tiles.length, 3);
    assert.equal(tiles[0]?.href, inventory.sections[0]?.path);
    assert.equal(tiles[1]?.href, finance.sections[0]?.path);
    assert.equal(tiles[2]?.href, org.sections[0]?.path);
  });

  it("marks active module with active: true", () => {
    const tiles = buildLauncherTiles({
      currentModule: inventory,
      modules: SAMPLE_MODULES,
      t,
    });

    const activeTile = tiles.find((tile) => tile.active);
    assert.ok(activeTile);
    assert.equal(activeTile?.key, inventory.key);
  });

  it("marks no module active when currentModule is null", () => {
    const tiles = buildLauncherTiles({
      currentModule: null,
      modules: SAMPLE_MODULES,
      t,
    });

    const activeTile = tiles.find((tile) => tile.active);
    assert.equal(activeTile, undefined);
  });

  it("filters tiles by search query", () => {
    const tiles = buildLauncherTiles({
      currentModule: null,
      modules: SAMPLE_MODULES,
      organization: SAMPLE_ORG,
      t,
    });

    const filtered = filterLauncherTiles(tiles, t(inventory.labelKey));
    assert.equal(filtered.length, 1);
    assert.equal(filtered[0]?.key, inventory.key);

    const empty = filterLauncherTiles(tiles, "nonexistent-query-xyz");
    assert.equal(empty.length, 0);
  });
});
