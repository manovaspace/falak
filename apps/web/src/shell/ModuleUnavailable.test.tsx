import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { messages } from "../lib/i18n";
import { cleanup, renderWithProviders, screen } from "../test/render";
import ModuleUnavailable from "./ModuleUnavailable";

describe("disabled module empty state", () => {
  afterEach(() => cleanup());

  it("renders the localized message and calls no data API", () => {
    const realFetch = globalThis.fetch;
    let calls = 0;
    globalThis.fetch = (async () => {
      calls += 1;
      throw new Error("the disabled route must not call the data layer");
    }) as typeof fetch;

    try {
      renderWithProviders(<ModuleUnavailable module="inventory" />);
      assert.ok(screen.getByText(messages.fa.orgUnavailableTitle));
      assert.ok(screen.getByText(new RegExp(messages.fa.orgModuleInventory)));
      assert.equal(calls, 0);
    } finally {
      globalThis.fetch = realFetch;
    }
  });
});
