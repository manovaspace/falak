import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { createElement } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { I18nProvider, messages } from "../lib/i18n";
import { OrgPicker } from "./org-switcher";

const ONLY = { id: "org-a", name: "Anabi" };
const ORGS = [ONLY, { id: "org-b", name: "Saffron" }];

function renderPicker(orgs: typeof ORGS) {
  return renderToStaticMarkup(
    createElement(
      I18nProvider,
      null,
      createElement(OrgPicker, { orgs, onSelect: () => {} }),
    ),
  );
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
