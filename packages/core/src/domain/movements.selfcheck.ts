/**
 * Runnable assert demo for applyMovement + computeBalances.
 * Fail-fast if receive → transfer → waste path breaks.
 */
import assert from "node:assert/strict";

import { balanceKey, computeBalances, getBalance } from "./balances";
import { applyMovement, MovementError } from "./movements";
import { OPS_SCHEMA_VERSION, type OpsState } from "./types";

function baseState(): OpsState {
  return {
    schemaVersion: OPS_SCHEMA_VERSION,
    items: [
      {
        id: "item-a",
        name: "Test item",
        categoryId: "cat-protein",
        categorySlug: "protein",
        storageRequirement: "fridge",
        unit: "kg",
        active: true,
      },
    ],
    locations: [
      {
        id: "loc-from",
        name: "Store",
        parentId: null,
        path: "/loc-from",
        depth: 0,
        isFacility: true,
        storageCapability: "fridge",
        zoneSlug: "inventory_storage",
        classSlug: "perishable",
        active: true,
      },
      {
        id: "loc-to",
        name: "Line",
        parentId: null,
        path: "/loc-to",
        depth: 0,
        isFacility: false,
        storageCapability: "fridge",
        zoneSlug: "active_service",
        classSlug: "cold_line",
        active: true,
      },
    ],
    locationPars: [],
    movements: [],
    meta: { seededAt: "2026-01-01T00:00:00.000Z" },
  };
}

function run(): void {
  let state = baseState();

  state = applyMovement(state, {
    type: "receive",
    itemId: "item-a",
    qty: 10,
    toLocationId: "loc-from",
    unitPrice: 100,
    actorRole: "manager",
    actorLabel: "Manager",
    id: "m1",
  });

  let bal = computeBalances(state);
  assert.equal(getBalance(bal, "item-a", "loc-from"), 10);
  assert.equal(state.items[0]?.unitCostToman, 100);

  state = applyMovement(state, {
    type: "transfer",
    itemId: "item-a",
    qty: 4,
    fromLocationId: "loc-from",
    toLocationId: "loc-to",
    actorRole: "staff",
    actorLabel: "Staff",
    id: "m2",
  });

  bal = computeBalances(state);
  assert.equal(getBalance(bal, "item-a", "loc-from"), 6);
  assert.equal(getBalance(bal, "item-a", "loc-to"), 4);

  assert.throws(
    () =>
      applyMovement(state, {
        type: "transfer",
        itemId: "item-a",
        qty: 99,
        fromLocationId: "loc-from",
        toLocationId: "loc-to",
        actorRole: "staff",
        actorLabel: "Staff",
      }),
    (err: unknown) =>
      err instanceof MovementError && /Insufficient/.test(err.message),
  );

  state = applyMovement(state, {
    type: "waste",
    itemId: "item-a",
    qty: 1,
    fromLocationId: "loc-to",
    reasonCode: "spoiled",
    actorRole: "staff",
    actorLabel: "Staff",
    id: "m3",
  });

  bal = computeBalances(state);
  assert.equal(getBalance(bal, "item-a", "loc-to"), 3);
  assert.equal(bal.get(balanceKey("item-a", "loc-from")), 6);

  assert.throws(
    () =>
      applyMovement(state, {
        type: "waste",
        itemId: "item-a",
        qty: 1,
        fromLocationId: "loc-to",
        actorRole: "staff",
        actorLabel: "Staff",
      }),
    (err: unknown) =>
      err instanceof MovementError && /reason/.test(err.message),
  );

  state = applyMovement(state, {
    type: "adjust",
    itemId: "item-a",
    qty: -2,
    toLocationId: "loc-from",
    actorRole: "manager",
    actorLabel: "Manager",
    id: "m4",
  });
  bal = computeBalances(state);
  assert.equal(getBalance(bal, "item-a", "loc-from"), 4);

  assert.throws(
    () =>
      applyMovement(state, {
        type: "adjust",
        itemId: "item-a",
        qty: -99,
        toLocationId: "loc-from",
        actorRole: "manager",
        actorLabel: "Manager",
      }),
    (err: unknown) =>
      err instanceof MovementError && /negative/.test(err.message),
  );

  state = applyMovement(state, {
    type: "issue",
    itemId: "item-a",
    qty: 1,
    fromLocationId: "loc-to",
    actorRole: "staff",
    actorLabel: "Staff",
    id: "m5",
  });
  bal = computeBalances(state);
  assert.equal(getBalance(bal, "item-a", "loc-to"), 2);

  // 4-action stock movement test: intake and usage
  state = applyMovement(state, {
    type: "intake",
    itemId: "item-a",
    qty: 5,
    toLocationId: "loc-from",
    unitPrice: 150,
    actorRole: "manager",
    actorLabel: "Manager",
    id: "m6",
  });
  bal = computeBalances(state);
  assert.equal(getBalance(bal, "item-a", "loc-from"), 9);
  assert.equal(state.items[0]?.unitCostToman, 150);

  state = applyMovement(state, {
    type: "usage",
    itemId: "item-a",
    qty: 2,
    fromLocationId: "loc-to",
    usagePurpose: "recipe_batch",
    actorRole: "staff",
    actorLabel: "Staff",
    id: "m7",
  });
  bal = computeBalances(state);
  assert.equal(getBalance(bal, "item-a", "loc-to"), 0);

  assert.equal(state.movements.at(-1)?.source, "manual");
  assert.equal(state.movements.at(-1)?.usagePurpose, "recipe_batch");

  console.log("movements.selfcheck: ok");
}

run();
