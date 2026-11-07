import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { parseSessionBranding } from "./auth-client";

describe("session branding", () => {
  it("returns null when the session has no branding", () => {
    assert.equal(parseSessionBranding(undefined), null);
    assert.equal(parseSessionBranding(null), null);
    assert.equal(parseSessionBranding({ display_name: null }), null);
  });

  it("normalises stored colours and keeps the image URLs", () => {
    const branding = parseSessionBranding({
      display_name: "  Fryto Stock  ",
      primary: "#B82132",
      accent: "#8D1523",
      primary_foreground: "#FFF",
      logo_url: "/api/v1/branding/logo",
      icon_url: null,
    });
    assert.deepEqual(branding, {
      display_name: "Fryto Stock",
      primary: "#b82132",
      accent: "#8d1523",
      primary_foreground: null,
      logo_url: "/api/v1/branding/logo",
      icon_url: null,
    });
  });

  it("drops an invalid primary instead of feeding it to the theme", () => {
    const branding = parseSessionBranding({
      display_name: "Fryto",
      primary: "red",
      accent: "#B82132",
    });
    assert.equal(branding?.primary, null);
    assert.equal(branding?.accent, "#b82132");
  });
});
