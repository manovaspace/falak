import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { cleanup, renderWithProviders } from "../test/render";
import Icon from "./Icon";

describe("Icon", () => {
  afterEach(() => cleanup());

  it("renders shared glyphs for mapped names and keeps data-icon for RTL CSS", () => {
    const { container } = renderWithProviders(<Icon name="back" />);
    const svg = container.querySelector("svg");
    assert.ok(svg);
    assert.equal(svg.getAttribute("data-icon"), "back");
    assert.equal(svg.getAttribute("aria-hidden"), "true");
  });

  it("falls back to local paths for names not yet in @manovaspace/ui", () => {
    const receipt = renderWithProviders(<Icon name="receipt" />);
    const receiptSvg = receipt.container.querySelector("svg");
    assert.ok(receiptSvg);
    assert.equal(receiptSvg.getAttribute("data-icon"), "receipt");
    assert.equal(receiptSvg.getAttribute("aria-hidden"), "true");
    assert.ok(receiptSvg.querySelector("path"));

    cleanup();

    const apps = renderWithProviders(<Icon name="apps" />);
    const appsSvg = apps.container.querySelector("svg");
    assert.ok(appsSvg);
    assert.equal(appsSvg.getAttribute("data-icon"), "apps");
    assert.equal(appsSvg.getAttribute("aria-hidden"), "true");
    assert.ok(appsSvg.querySelector("rect"));
  });
});
