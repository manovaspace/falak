import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { ActiveSiteProvider } from "../lib/active-site";
import type { CapabilityManifest } from "../lib/capabilities";
import { messages } from "../lib/i18n";
import {
  cleanup,
  fireEvent,
  renderWithProviders,
  screen,
} from "../test/render";
import ActiveSiteSwitcher from "./ActiveSiteSwitcher";

const MANIFEST: CapabilityManifest = {
  org_id: "org-1",
  version: "1",
  modules: ["finance"],
  permissions: { "structure.sites.read": { scope: "org" } },
  fields: {},
};

const SITES = [
  { id: "s1", name: "مرکز الف", active: true },
  { id: "s2", name: "مرکز ب", active: true },
];

describe("ActiveSiteSwitcher", () => {
  afterEach(() => {
    cleanup();
    window.localStorage.clear();
  });

  it("renders nothing when only one active site exists", () => {
    const { container } = renderWithProviders(
      <ActiveSiteProvider
        orgId="org-1"
        subject="u1"
        sites={[SITES[0]!]}
        manifest={MANIFEST}
        canReadSites
      >
        <ActiveSiteSwitcher />
      </ActiveSiteProvider>,
    );
    assert.equal(container.innerHTML, "");
  });

  it("switches the active site from the popover list", () => {
    renderWithProviders(
      <ActiveSiteProvider
        orgId="org-1"
        subject="u1"
        sites={SITES}
        manifest={MANIFEST}
        canReadSites
      >
        <ActiveSiteSwitcher />
      </ActiveSiteProvider>,
      { locale: "fa" },
    );

    const trigger = screen.getByRole("button", {
      name: new RegExp(messages.fa.activeSiteSwitchAria),
    });
    assert.ok(
      trigger.textContent?.includes(messages.fa.transactionSiteWholeOrg),
    );

    fireEvent.click(trigger);
    fireEvent.click(screen.getByRole("option", { name: "مرکز ب" }));

    assert.ok(
      screen
        .getByRole("button", {
          name: new RegExp(messages.fa.activeSiteSwitchAria),
        })
        .textContent?.includes("مرکز ب"),
    );
  });
});
