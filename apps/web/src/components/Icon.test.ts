import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { createElement } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import Icon from "./Icon";

describe("Icon", () => {
  it("renders shared glyphs for mapped names and keeps data-icon for RTL CSS", () => {
    const markup = renderToStaticMarkup(createElement(Icon, { name: "back" }));
    assert.match(markup, /<svg/);
    assert.match(markup, /data-icon="back"/);
    assert.match(markup, /aria-hidden="true"/);
  });

  it("falls back to local paths for names not yet in @manovaspace/ui", () => {
    const markup = renderToStaticMarkup(
      createElement(Icon, { name: "receipt" }),
    );
    assert.match(markup, /data-icon="receipt"/);
    assert.match(markup, /<path/);

    const appsMarkup = renderToStaticMarkup(
      createElement(Icon, { name: "apps" }),
    );
    assert.match(appsMarkup, /data-icon="apps"/);
    assert.match(appsMarkup, /<rect/);
  });
});
