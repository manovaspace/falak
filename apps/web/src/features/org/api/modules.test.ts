import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { QueryClient } from "@tanstack/react-query";
import { moduleKeys } from "./keys";
import { afterModuleChange } from "./modules";

describe("module data", () => {
  it("keys the module list under modules", () => {
    assert.deepEqual([...moduleKeys.all], ["modules"]);
  });

  it("invalidates the module list and reloads the session after a change", async () => {
    const client = new QueryClient();
    client.setQueryData(moduleKeys.all, { modules: [], can_manage: true });
    let reloads = 0;
    await afterModuleChange(client, async () => {
      reloads += 1;
      return true;
    });
    assert.equal(reloads, 1);
    assert.equal(client.getQueryState(moduleKeys.all)?.isInvalidated, true);
  });
});
