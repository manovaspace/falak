import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { createElement, type ReactElement } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { I18nProvider, messages } from "../lib/i18n";
import { OrgPicker } from "./org-picker";
import { OrgSwitchList } from "./org-switch-list";
import OrgWorkspaceSwitcher from "./org-workspace-switcher";

const ONLY = { id: "org-a", name: "Anabi" };
const ORGS = [ONLY, { id: "org-b", name: "Saffron" }];

function render(element: ReactElement) {
  return renderToStaticMarkup(createElement(I18nProvider, null, element));
}

function renderPicker(orgs: typeof ORGS) {
  return render(createElement(OrgPicker, { orgs, onSelect: () => {} }));
}

describe("organization picker", () => {
  it("lists every organization when there are two or more", () => {
    const html = renderPicker(ORGS);
    assert.match(html, new RegExp(messages.fa.orgPickerTitle));
    assert.match(html, /Anabi/);
    assert.match(html, /Saffron/);
  });

  it("is skipped for a single organization", () => {
    assert.equal(renderPicker([ONLY]), "");
  });

  it("is skipped when the account has no organizations", () => {
    assert.equal(renderPicker([]), "");
  });
});

describe("organization switch list", () => {
  it("keeps the active organization visible and blocks every row while pending", () => {
    const html = render(
      createElement(OrgSwitchList, {
        orgs: ORGS,
        activeOrgId: ONLY.id,
        pendingOrgId: "org-b",
        onSelect: () => {},
      }),
    );
    assert.match(html, /aria-current="true"[^>]*>[\s\S]*Anabi/);
    assert.match(html, /data-slot="spinner"/);
    assert.equal(html.match(/disabled=""/g)?.length, 2);
  });

  it("locks every row when disabled", () => {
    const html = render(
      createElement(OrgSwitchList, {
        orgs: ORGS,
        activeOrgId: ONLY.id,
        onSelect: () => {},
        disabled: true,
      }),
    );
    assert.equal(html.match(/disabled=""/g)?.length, 2);
    assert.doesNotMatch(html, /data-slot="spinner"/);
  });
});

describe("header workspace switcher", () => {
  it("uses the kit control and keeps the current organization name", () => {
    const html = render(
      createElement(OrgWorkspaceSwitcher, {
        org: ONLY,
        orgs: ORGS,
        activeOrgId: ONLY.id,
        onSwitch: () => true,
      }),
    );
    assert.match(html, /data-slot="workspace-switcher"/);
    assert.match(html, /data-slot="workspace-switcher-trigger"/);
    assert.match(html, /aria-haspopup="listbox"/);
    assert.match(html, /Anabi/);
    assert.match(html, new RegExp(messages.fa.orgSwitch));
    assert.doesNotMatch(html, /Saffron/);
  });

  it("uses the Persian direction from the locale", () => {
    const html = render(
      createElement(OrgWorkspaceSwitcher, {
        org: ONLY,
        orgs: ORGS,
        onSwitch: () => true,
      }),
    );
    assert.match(html, /dir="rtl"/);
  });

  it("renders no trigger for a single organization", () => {
    const html = render(
      createElement(OrgWorkspaceSwitcher, {
        org: ONLY,
        orgs: [ONLY],
        onSwitch: () => true,
      }),
    );
    assert.match(html, /data-state="single"/);
    assert.doesNotMatch(html, /aria-haspopup/);
    assert.match(html, /Anabi/);
  });

  it("renders the kit empty state when the list is empty", () => {
    const html = render(
      createElement(OrgWorkspaceSwitcher, {
        org: ONLY,
        orgs: [],
        onSwitch: () => true,
      }),
    );
    assert.match(html, /data-state="empty"/);
    assert.match(html, new RegExp(messages.fa.empty));
  });

  it("locks the trigger when there is no switch handler", () => {
    const html = render(
      createElement(OrgWorkspaceSwitcher, {
        org: ONLY,
        orgs: ORGS,
      }),
    );
    assert.match(html, /data-disabled="true"/);
    assert.match(html, /<button[^>]*disabled=""/);
  });
});
