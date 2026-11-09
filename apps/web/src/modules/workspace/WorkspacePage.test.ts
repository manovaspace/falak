import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

describe("workspace home", () => {
  const source = fs.readFileSync(
    path.resolve(__dirname, "./WorkspacePage.tsx"),
    "utf8",
  );

  it("renders one card per catalog module in a 1, 2, 4 column grid", () => {
    assert.ok(source.includes("MODULE_REGISTRY.map"));
    assert.ok(
      source.includes(
        "m-0 grid list-none grid-cols-1 gap-4 p-0 md:grid-cols-2 xl:grid-cols-4",
      ),
    );
  });

  it("shows switched-off modules as dashed cards with the plan copy", () => {
    assert.ok(source.includes('"border-dashed shadow-none"'));
    assert.ok(source.includes('t("moduleNotInPlanOrOff")'));
  });

  it("titles the page with the tenant and counts the modules that are on", () => {
    assert.ok(
      source.includes('t("workspaceTitle").replace("{tenant}", tenantName)'),
    );
    assert.ok(source.includes('t("modulesOn")'));
  });

  it("reads enabled modules from the session and uses kit cards and tokens only", () => {
    assert.ok(source.includes("useModules()"));
    assert.equal(source.includes("/api/v1/modules"), false);
    assert.ok(source.includes('from "@manovaspace/ui"'));
    assert.equal(/style\s*=\s*\{\{/.test(source), false);
    assert.equal(/#[0-9a-fA-F]{3,8}\b/.test(source), false);
    assert.equal(/[؀-ۿ]/.test(source), false);
  });
});
