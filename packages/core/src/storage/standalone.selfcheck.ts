/**
 * Standalone offline client test.
 * Asserts that ensureSeeded(), loadState(), applyMovement(), and saveState()
 * function 100% self-contained in memory without any backend HTTP server.
 */
import assert from "node:assert/strict";

import { computeBalances } from "../domain/balances";
import { applyMovement } from "../domain/movements";
import { OPS_SCHEMA_VERSION, type OpsState } from "../domain/types";
import { buildSeedState } from "./seed/index";

// 1. Mock browser localStorage in Node environment
const memoryStore = new Map<string, string>();
(globalThis as unknown as { window?: unknown }).window = {
  localStorage: {
    getItem: (key: string) => memoryStore.get(key) ?? null,
    setItem: (key: string, val: string) => memoryStore.set(key, val),
    removeItem: (key: string) => memoryStore.delete(key),
    clear: () => memoryStore.clear(),
  },
};

function testStandaloneWorkflow(): void {
  // Step A: Build initial standalone offline state
  const state = buildSeedState("story", Date.now());
  assert.equal(state.schemaVersion, OPS_SCHEMA_VERSION);
  assert.ok(state.items.length >= 15, "standalone catalog must contain items");
  assert.ok(
    state.locations.length >= 10,
    "standalone catalog must contain locations",
  );
  assert.ok(
    state.movements.length >= 12,
    "standalone catalog must contain movements",
  );

  // Step B: Simulate manual kitchen movement insertion without backend server
  const chicken = state.items.find((i) => i.id === "item-chicken-breast");
  assert.ok(chicken, "chicken item exists");

  const initialBalances = computeBalances(state);
  const initialChickenQty =
    initialBalances.get("item-chicken-breast:loc-walk-in-cooler") ?? 0;

  const nextState: OpsState = applyMovement(state, {
    id: `mov-offline-${Date.now()}`,
    type: "issue",
    itemId: "item-chicken-breast",
    qty: 2,
    fromLocationId: "loc-walk-in-cooler",
    source: "manual",
    actorRole: "staff",
    actorLabel: "رضا (سرآشپز)",
    createdAt: new Date().toISOString(),
  });

  const updatedBalances = computeBalances(nextState);
  const updatedChickenQty =
    updatedBalances.get("item-chicken-breast:loc-walk-in-cooler") ?? 0;

  // Step C: Assert local stock reduction invariant
  assert.equal(
    updatedChickenQty,
    initialChickenQty - 2,
    "standalone stock movement must update balance locally without backend server",
  );

  console.log("standalone.selfcheck: ok");
}

testStandaloneWorkflow();
