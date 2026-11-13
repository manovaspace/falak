import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";
import { createElement } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { TextField } from "./ui";

describe("TextField", () => {
  it("links the label to the input and renders the error", () => {
    const markup = renderToStaticMarkup(
      createElement(TextField, {
        id: "name",
        label: "Name",
        error: "Required",
      }),
    );
    assert.match(markup, /<label[^>]*for="name"/);
    assert.match(markup, /<input[^>]*id="name"/);
    assert.match(markup, /aria-invalid="true"/);
    assert.match(markup, /Required/);
  });

  it("generates a stable id when none is passed", () => {
    const markup = renderToStaticMarkup(
      createElement(TextField, { label: "Search" }),
    );
    const id = /<input[^>]*id="([^"]+)"/.exec(markup)?.[1];
    assert.ok(id, "input should have an id");
    assert.match(markup, new RegExp(`for="${id}"`));
    assert.doesNotMatch(markup, /aria-invalid="true"/);
  });

  it("points the input at its error text", () => {
    const markup = renderToStaticMarkup(
      createElement(TextField, {
        id: "amount",
        label: "Amount",
        error: "Required",
      }),
    );
    const describedBy = /aria-describedby="([^"]+)"/.exec(markup)?.[1];
    assert.equal(describedBy, "amount-error");
    assert.match(markup, /id="amount-error"[\s\S]*Required/);
  });
});

describe("search fields", () => {
  const callSites = [
    "components/CatalogEntryDialog.tsx",
    "components/wizards/EntityPickerPage.tsx",
    "components/wizards/WizardComponents.tsx",
    "components/SearchableSelect.tsx",
    "app/(ops)/inventory/history/items/page.tsx",
  ];
  const root = path.resolve(__dirname, "..");

  it("renders every search box with the kit SearchInput", () => {
    for (const file of callSites) {
      const source = fs.readFileSync(path.join(root, file), "utf-8");
      assert.match(
        source,
        /<SearchInput[\s\S]*?\/>/,
        `${file} must render SearchInput`,
      );
      assert.doesNotMatch(
        source,
        /<SearchField\b/,
        `${file} must not render the removed local SearchField`,
      );
    }
  });

  it("removes the local SearchField and SelectField from ui.tsx", () => {
    const source = fs.readFileSync(path.resolve(__dirname, "ui.tsx"), "utf-8");
    assert.doesNotMatch(source, /function SearchField\b/);
    assert.doesNotMatch(source, /function SelectField\b/);
  });

  it("keeps the search-field class on the plain search boxes", () => {
    const plain = callSites.filter(
      (file) => !file.endsWith("SearchableSelect.tsx"),
    );
    for (const file of plain) {
      const source = fs.readFileSync(path.join(root, file), "utf-8");
      assert.match(
        source,
        /className="search-field"/,
        `${file} keeps the search-field class`,
      );
    }
  });
});

/**
 * The shared fields are the only place the error wiring lives, so a source
 * guard is enough: every field that sets `aria-invalid` must also point at the
 * message that explains it.
 */
describe("ui field source", () => {
  const source = fs.readFileSync(path.resolve(__dirname, "ui.tsx"), "utf-8");

  it("pairs every aria-invalid field with aria-describedby", () => {
    const invalidTags = source.match(/<[^>]*aria-invalid[^>]*>/g) ?? [];
    assert.ok(invalidTags.length > 0, "expected at least one invalid field");
    for (const tag of invalidTags) {
      assert.match(
        tag,
        /aria-describedby/,
        `field marked invalid without a description:\n${tag}`,
      );
    }
  });

  it("gives each error message the id the field references", () => {
    assert.match(source, /const errorId = `/);
    assert.match(source, /<FieldMessage id=\{errorId\}>/);
    assert.match(source, /<span className="field__error" id=\{errorId\}>/);
  });
});

/**
 * The kit SearchInput puts the border, radius and shadow on its wrapper and
 * sizes the inner input to fill it. A rule that targets the inner input would
 * stack a second box inside the wrapper, so none may exist.
 */
describe("search field styles", () => {
  const css = fs.readFileSync(
    path.resolve(__dirname, "../app/globals.css"),
    "utf-8",
  );

  it("sizes the kit search wrapper, not its inner input", () => {
    assert.doesNotMatch(css, /\.search-field\s+input\b/);
    assert.doesNotMatch(css, /\.toolbar\s+\.search-field\s+input\b/);
    assert.match(css, /\.search-field \{[^}]*height: 4rem;/);
    assert.match(css, /\.toolbar \.search-field \{[^}]*height: 2\.75rem;/);
  });
});
