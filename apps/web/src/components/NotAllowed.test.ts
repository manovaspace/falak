import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { createElement } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { I18nProvider } from "../lib/i18n";
import NotAllowed from "./NotAllowed";

function renderNotAllowed() {
  return renderToStaticMarkup(
    createElement(I18nProvider, null, createElement(NotAllowed)),
  );
}

describe("NotAllowed", () => {
  it("renders a heading, the hint and a link home", () => {
    const markup = renderNotAllowed();

    assert.match(
      markup,
      /<h1[^>]*>به این بخش دسترسی ندارید<\/h1>/,
      "the denial must be a real h1 in Persian",
    );
    assert.match(
      markup,
      /برای دسترسی، با مدیر سیستم تماس بگیرید\./,
      "the screen must tell the user how to get access",
    );
    assert.match(markup, /href="\/"/, "the action must link home");
    assert.match(markup, /بازگشت به خانه/, "the action must be labelled");
  });

  it("contains zero raw inline style attributes or hardcoded hex colors", () => {
    const source = renderNotAllowed();
    assert.equal(/style\s*=\s*\{\{/.test(source), false);
    assert.equal(/#[0-9a-fA-F]{3,8}\b/.test(source), false);
  });
});
