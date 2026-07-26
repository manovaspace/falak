/**
 * Runnable assert demo for computeStockAlerts.
 * Fail-fast if house / location severity bands break.
 */
import assert from "node:assert/strict";

import {
  computeStockAlerts,
  summarizeAlerts,
  validateParThresholds,
} from "./alerts";
import { applyMovement } from "./movements";
import { OPS_SCHEMA_VERSION, type OpsState } from "./types";

function baseState(): OpsState {
  return {
    schemaVersion: OPS_SCHEMA_VERSION,
    items: [
      {
        id: "item-a",
        name: "Test item",
        categorySlug: "protein",
        unit: "kg",
        minQty: 5,
        warnQty: 10,
        active: true,
      },
      {
        id: "item-b",
        name: "No pars",
        categorySlug: "produce",
        unit: "kg",
        active: true,
      },
    ],
    locations: [
      {
        id: "loc-store",
        name: "Store",
        zoneSlug: "inventory_storage",
        classSlug: "perishable",
        parentId: null,
        active: true,
      },
      {
        id: "loc-line",
        name: "Line",
        zoneSlug: "active_service",
        classSlug: "cold_line",
        parentId: null,
        active: true,
      },
    ],
    locationPars: [
      {
        itemId: "item-a",
        locationId: "loc-line",
        minQty: 1,
        warnQty: 3,
      },
    ],
    movements: [],
    meta: { seededAt: "2026-01-01T00:00:00.000Z" },
  };
}

function run(): void {
  assert.equal(validateParThresholds(5, 4), "warnQty must be ≥ minQty");
  assert.equal(validateParThresholds(5, 5), null);

  let state = baseState();
  let alerts = computeStockAlerts(state);
  // zero stock → house critical + line critical
  assert.equal(alerts.length, 2);
  assert.ok(alerts.every((a) => a.severity === "critical"));
  assert.deepEqual(summarizeAlerts(alerts), { critical: 2, approaching: 0 });

  state = applyMovement(state, {
    type: "receive",
    itemId: "item-a",
    qty: 8,
    toLocationId: "loc-store",
    actorRole: "manager",
    actorLabel: "Manager",
    id: "m1",
  });
  alerts = computeStockAlerts(state);
  const house = alerts.find((a) => a.scope === "house");
  const line = alerts.find((a) => a.scope === "location");
  assert.equal(house?.severity, "approaching");
  assert.equal(house?.qty, 8);
  assert.equal(line?.severity, "critical");
  assert.equal(line?.qty, 0);

  state = applyMovement(state, {
    type: "transfer",
    itemId: "item-a",
    qty: 2,
    fromLocationId: "loc-store",
    toLocationId: "loc-line",
    actorRole: "staff",
    actorLabel: "Staff",
    id: "m2",
  });
  alerts = computeStockAlerts(state);
  assert.equal(
    alerts.find((a) => a.scope === "house")?.severity,
    "approaching",
  );
  assert.equal(
    alerts.find((a) => a.scope === "location")?.severity,
    "approaching",
  );

  state = applyMovement(state, {
    type: "receive",
    itemId: "item-a",
    qty: 20,
    toLocationId: "loc-store",
    actorRole: "manager",
    actorLabel: "Manager",
    id: "m3",
  });
  state = applyMovement(state, {
    type: "transfer",
    itemId: "item-a",
    qty: 2,
    fromLocationId: "loc-store",
    toLocationId: "loc-line",
    actorRole: "staff",
    actorLabel: "Staff",
    id: "m4",
  });
  alerts = computeStockAlerts(state);
  assert.equal(alerts.length, 0);

  console.log("alerts.selfcheck: ok");
}

run();
