import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import {
  cleanup,
  fireEvent,
  renderWithProviders,
  screen,
} from "../test/render";
import {
  ActiveSiteProvider,
  activeSiteStorageKey,
  allowedActiveSites,
  resolveActiveSiteId,
  useActiveSite,
} from "./active-site";
import type { CapabilityManifest } from "./capabilities";

const SITES = [
  { id: "s1", name: "مرکز الف", active: true },
  { id: "s2", name: "مرکز ب", active: true },
  { id: "s3", name: "بسته", active: false },
];

function makeManifest(
  permissions: CapabilityManifest["permissions"],
): CapabilityManifest {
  return {
    org_id: "org-1",
    version: "1",
    modules: ["finance"],
    permissions,
    fields: {},
  };
}

function Probe() {
  const { activeSiteId, activeSite, sites, setActiveSiteId } = useActiveSite();
  return (
    <div>
      <span data-testid="active-id">{activeSiteId}</span>
      <span data-testid="active-name">{activeSite?.name ?? "none"}</span>
      <span data-testid="site-count">{sites.length}</span>
      <button type="button" onClick={() => setActiveSiteId("s2")}>
        pick-s2
      </button>
      <button type="button" onClick={() => setActiveSiteId("")}>
        clear
      </button>
    </div>
  );
}

describe("active-site helpers and provider", () => {
  afterEach(() => {
    cleanup();
    window.localStorage.clear();
  });

  it("hides selector for single-site, missing permission, or one allowed site", () => {
    const orgManifest = makeManifest({
      "structure.sites.read": { scope: "org" },
    });
    assert.deepEqual(allowedActiveSites(SITES, orgManifest, false), []);
    assert.deepEqual(allowedActiveSites([SITES[0]!], orgManifest, true), []);

    const oneSiteManifest = makeManifest({
      "structure.sites.read": { scope: "sites", sites: ["s1"] },
      "finance.entries.write": { scope: "sites", sites: ["s1"] },
    });
    assert.deepEqual(allowedActiveSites(SITES, oneSiteManifest, true), []);

    const twoSiteManifest = makeManifest({
      "structure.sites.read": { scope: "sites", sites: ["s1", "s2"] },
      "finance.entries.write": { scope: "sites", sites: ["s1"] },
    });
    assert.deepEqual(
      allowedActiveSites(SITES, twoSiteManifest, true).map((s) => s.id),
      ["s1", "s2"],
    );
  });

  it("resolves only allowed active site ids", () => {
    assert.equal(resolveActiveSiteId("s1", SITES.slice(0, 2)), "s1");
    assert.equal(resolveActiveSiteId("unknown", SITES.slice(0, 2)), "");
    assert.equal(resolveActiveSiteId(null, SITES.slice(0, 2)), "");
  });

  it("persists active site per org and subject in localStorage", () => {
    const manifest = makeManifest({ "structure.sites.read": { scope: "org" } });
    const key = activeSiteStorageKey("org-1", "user-1")!;
    window.localStorage.setItem(key, "s1");

    renderWithProviders(
      <ActiveSiteProvider
        orgId="org-1"
        subject="user-1"
        sites={SITES}
        manifest={manifest}
        canReadSites
      >
        <Probe />
      </ActiveSiteProvider>,
    );

    assert.equal(screen.getByTestId("active-id").textContent, "s1");
    assert.equal(screen.getByTestId("active-name").textContent, "مرکز الف");
    assert.equal(screen.getByTestId("site-count").textContent, "2");

    fireEvent.click(screen.getByRole("button", { name: "pick-s2" }));
    assert.equal(screen.getByTestId("active-id").textContent, "s2");
    assert.equal(window.localStorage.getItem(key), "s2");

    fireEvent.click(screen.getByRole("button", { name: "clear" }));
    assert.equal(screen.getByTestId("active-id").textContent, "");
    assert.equal(window.localStorage.getItem(key), null);
  });
});
