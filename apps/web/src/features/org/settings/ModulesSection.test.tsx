import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { createElement, type ReactElement } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import type { ModuleEntry } from "../../../lib/data/modules";
import { I18nProvider, messages } from "../../../lib/i18n";
import { ModuleRow, type ModuleRowProps } from "./ModulesSection";

function entry(overrides: Partial<ModuleEntry> = {}): ModuleEntry {
  return {
    key: "finance",
    name_fa: "مالی",
    name_en: "Finance",
    description_fa: "",
    description_en: "",
    icon: "receipt",
    state: "available",
    request: null,
    ...overrides,
  };
}

function render(props: Partial<ModuleRowProps>) {
  const element: ReactElement = createElement(
    I18nProvider,
    null,
    createElement(ModuleRow, {
      module: entry(),
      canManage: true,
      pending: false,
      onSetEnabled: () => {},
      onRequest: () => {},
      ...props,
    }),
  );
  return renderToStaticMarkup(element);
}

describe("ModuleRow", () => {
  it("shows a switch that is on for an enabled module", () => {
    const html = render({ module: entry({ state: "enabled" }) });
    assert.match(
      html,
      /role="switch"[^>]*aria-checked="true"|aria-checked="true"[^>]*role="switch"/,
    );
  });

  it("shows a switch that is off for an available module", () => {
    const html = render({ module: entry({ state: "available" }) });
    assert.match(html, /aria-checked="false"/);
    assert.doesNotMatch(html, new RegExp(messages.fa.moduleRequestUpgrade));
  });

  it("offers a request upgrade button for a module outside the plan", () => {
    const html = render({ module: entry({ state: "not_in_plan" }) });
    assert.match(html, new RegExp(messages.fa.moduleRequestUpgrade));
    assert.doesNotMatch(html, /role="switch"/);
  });

  it("shows the request as sent instead of the button while a request is open", () => {
    const html = render({
      module: entry({
        state: "not_in_plan",
        request: { id: "r1", created_at: "2026-11-24T00:00:00Z" },
      }),
    });
    assert.match(html, new RegExp(messages.fa.moduleRequestSent));
    assert.doesNotMatch(html, new RegExp(messages.fa.moduleRequestUpgrade));
  });

  it("shows states read-only without the permission", () => {
    const enabled = render({
      module: entry({ state: "enabled" }),
      canManage: false,
    });
    assert.doesNotMatch(enabled, /role="switch"/);
    assert.match(enabled, new RegExp(messages.fa.moduleStateEnabled));

    const outside = render({
      module: entry({ state: "not_in_plan" }),
      canManage: false,
    });
    assert.doesNotMatch(outside, new RegExp(messages.fa.moduleRequestUpgrade));
  });

  it("disables the action while its request is in flight", () => {
    const html = render({
      module: entry({ state: "not_in_plan" }),
      pending: true,
    });
    assert.match(html, /<button[^>]*disabled[^>]*>[^<]*درخواست ارتقا/);
  });
});
