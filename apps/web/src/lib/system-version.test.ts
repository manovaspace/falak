import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { messages } from "./i18n";
import { systemVersionLabels } from "./system-version";

describe("version widget labels", () => {
  it("translates every label into Persian and English", () => {
    const persian = systemVersionLabels((key) => messages.fa[key]);
    const english = systemVersionLabels((key) => messages.en[key]);
    assert.equal(Object.keys(persian).length, 13);
    for (const [key, value] of Object.entries(persian)) {
      assert.ok(value && value.length > 0, `fa ${key}`);
    }
    assert.equal(persian.version, messages.fa.systemVersionLabel);
    assert.equal(english.version, "Version");
    assert.match(persian.version ?? "", /[؀-ۿ]/);
  });
});
