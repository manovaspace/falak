import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { MODULE_REGISTRY } from "./registry";

describe("rail icons", () => {
  it("gives every organization entry an icon, as the module entries have", () => {
    const org = MODULE_REGISTRY.find((manifest) => manifest.key === "org");
    assert.ok(org);
    for (const section of org.sections) {
      assert.ok(section.icon, `${section.path} needs a rail icon`);
    }
  });
});
