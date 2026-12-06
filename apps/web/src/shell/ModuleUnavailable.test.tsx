import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";
import { createElement } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { I18nProvider, messages } from "../lib/i18n";
import ModuleUnavailable from "./ModuleUnavailable";

describe("disabled module empty state", () => {
  it("renders the localized message and calls no data API", () => {
    const realFetch = globalThis.fetch;
    let calls = 0;
    globalThis.fetch = (async () => {
      calls += 1;
      throw new Error("the disabled route must not call the data layer");
    }) as typeof fetch;

    try {
      const html = renderToStaticMarkup(
        createElement(
          I18nProvider,
          null,
          createElement(ModuleUnavailable, { module: "inventory" }),
        ),
      );
      assert.match(html, new RegExp(messages.fa.orgUnavailableTitle));
      assert.match(html, new RegExp(messages.fa.orgModuleInventory));
      assert.equal(calls, 0);
    } finally {
      globalThis.fetch = realFetch;
    }
  });
});

describe("ops layout data gating", () => {
  const source = fs.readFileSync(
    path.resolve(__dirname, "../app/(ops)/layout.tsx"),
    "utf-8",
  );

  it("reads the store without a preload gate", () => {
    assert.equal(source.includes("dataEnabled"), false);
    assert.match(source, /useInventoryStore\(\)/);
  });

  it("renders the module empty state before permissions and data screens", () => {
    const moduleGate = source.indexOf('if (gate === "module-disabled")');
    const permissionGate = source.indexOf('if (gate === "forbidden")');
    assert.notEqual(moduleGate, -1);
    assert.notEqual(permissionGate, -1);
    assert.ok(moduleGate < permissionGate);
    assert.ok(source.includes("<ModuleUnavailable"));
  });
});
