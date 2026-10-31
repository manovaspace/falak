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
