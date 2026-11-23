import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";
import { createElement } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { OpenWorkspaceForm, workspaceSlugFromInput } from "./OpenWorkspaceForm";

const SUFFIX = ".falak.manova.space";

describe("workspace slug from input", () => {
  it("accepts a bare slug", () => {
    assert.equal(workspaceSlugFromInput("fryto", SUFFIX), "fryto");
  });

  it("accepts a full host ending with the suffix", () => {
    assert.equal(
      workspaceSlugFromInput("fryto.falak.manova.space", SUFFIX),
      "fryto",
    );
  });

  it("keeps the port of a suffix that carries one", () => {
    assert.equal(
      workspaceSlugFromInput(
        "fryto.falak.demo.manova.space:8443",
        ".falak.demo.manova.space:8443",
      ),
      "fryto",
    );
  });

  it("accepts a pasted URL of the tenant host", () => {
    for (const raw of [
      "https://fryto.falak.manova.space/",
      "https://fryto.falak.manova.space/login?next=%2F",
      "http://fryto.falak.manova.space#top",
    ]) {
      assert.equal(workspaceSlugFromInput(raw, SUFFIX), "fryto", raw);
    }
  });

  it("ignores case and surrounding spaces", () => {
    assert.equal(
      workspaceSlugFromInput("  Acme-Cafe.FALAK.manova.space ", SUFFIX),
      "acme-cafe",
    );
  });

  it("refuses an empty value and a value with inner spaces", () => {
    assert.equal(workspaceSlugFromInput("", SUFFIX), null);
    assert.equal(workspaceSlugFromInput("   ", SUFFIX), null);
    assert.equal(workspaceSlugFromInput("fry to", SUFFIX), null);
  });

  it("refuses a reserved label", () => {
    assert.equal(workspaceSlugFromInput("auth", SUFFIX), null);
    assert.equal(
      workspaceSlugFromInput("www.falak.manova.space", SUFFIX),
      null,
    );
    assert.equal(workspaceSlugFromInput("console", SUFFIX), null);
  });

  it("refuses invalid characters", () => {
    for (const raw of [
      "fry_to",
      "fryto!",
      "fryto.x",
      "1abc",
      "-abc",
      "ab--cd",
    ]) {
      assert.equal(workspaceSlugFromInput(raw, SUFFIX), null, raw);
    }
  });

  it("refuses a host with a wrong suffix", () => {
    assert.equal(
      workspaceSlugFromInput("fryto.falak.demo.manova.space", SUFFIX),
      null,
    );
    assert.equal(workspaceSlugFromInput("fryto.example.com", SUFFIX), null);
  });
});

describe("open workspace form", () => {
  const html = renderToStaticMarkup(
    createElement(OpenWorkspaceForm, { suffix: SUFFIX }),
  );

  it("renders one labelled LTR input named workspace", () => {
    assert.match(html, /name="workspace"/);
    assert.match(html, /dir="ltr"/);
    assert.match(html, /inputMode="url"|inputmode="url"/);
    assert.match(html, /autocapitalize="none"|autoCapitalize/);
    assert.match(html, /نشانی فضای کاری/);
  });

  it("shows the suffix as LTR text next to the input", () => {
    assert.ok(html.includes(SUFFIX));
  });

  it("renders the full-width submit button", () => {
    assert.match(html, /type="submit"/);
    assert.ok(html.includes("باز کردن"));
  });

  it("renders no alert before a failed submit", () => {
    assert.ok(!html.includes('role="alert"'));
  });

  it("uses no inline style", () => {
    const source = fs.readFileSync(
      path.resolve(__dirname, "OpenWorkspaceForm.tsx"),
      "utf-8",
    );
    assert.ok(!source.includes("style={"), "no raw inline styles");
  });
});
