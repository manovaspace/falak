import assert from "node:assert/strict";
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
});
