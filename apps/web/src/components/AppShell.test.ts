import assert from "node:assert/strict";
import { describe, it } from "node:test";
import AppShell, { type Page } from "./AppShell";

describe("AppShell Component Contract", () => {
  it("exports AppShell function and supports expected Page union", () => {
    assert.equal(typeof AppShell, "function");

    const samplePages: Page[] = [
      "home",
      "inventory",
      "activity",
      "settings",
      "profile",
      "catalog",
      "team",
      "reports",
    ];

    assert.equal(samplePages.length, 8);
  });
});
