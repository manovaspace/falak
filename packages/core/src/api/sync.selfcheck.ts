/**
 * Runnable assert test for Go Fiber API sync client.
 *
 * Two modes (auto-detected):
 *   ONLINE  — Go Fiber API running on :16000 → asserts real HTTP round-trips
 *   OFFLINE — server unavailable → asserts graceful fallback (standalone mode)
 */
import assert from "node:assert/strict";

import { OpsApiClient } from "./client";

async function testApiSync(): Promise<void> {
  const client = new OpsApiClient("http://localhost:16000/api/v1");

  // ── Step 1: Detect backend availability ───────────────────────────────────
  const isOnline = await client.checkHealth();
  console.log(
    `Backend status: ${isOnline ? "ONLINE (Go Fiber API on :16000)" : "OFFLINE (standalone mode)"}`,
  );

  if (isOnline) {
    // ── Step 2 (ONLINE): Assert real HTTP sync round-trips ─────────────────

    // Items endpoint
    const items = await client.getItems();
    assert.ok(Array.isArray(items), "getItems() must return an array");
    assert.ok(items.length >= 1, "backend must have seeded items");

    const first = items[0]!;
    assert.ok(typeof first.item_id === "string", "item has item_id");
    assert.ok(typeof first.item_name_fa === "string", "item has item_name_fa");
    assert.ok(
      typeof first.current_stock === "number",
      "item has current_stock",
    );
    assert.ok(
      ["NORMAL", "LOW", "CRITICAL", "OUT_OF_STOCK"].includes(
        first.stock_status,
      ),
      "item has valid stock_status",
    );

    console.log(`  ✓ ${items.length} items synced from Go API`);

    // Movements endpoint
    const movements = await client.getMovements();
    assert.ok(Array.isArray(movements), "getMovements() must return an array");
    console.log(`  ✓ ${movements.length} movements synced from Go API`);

    if (movements.length > 0) {
      const mov = movements[0]!;
      assert.ok(typeof mov.id === "string", "movement has id");
      assert.ok(
        typeof mov.movement_type === "string",
        "movement has movement_type",
      );
      assert.ok(typeof mov.quantity === "number", "movement has quantity");
    }

    // POST movement (create movement round-trip)
    const created = await client.createMovement({
      item_id: first.item_id,
      location_id: first.location_id,
      movement_type: "OUTBOUND",
      quantity: 0.5,
      operator_id: "op-test",
      operator_name: "رضا (تست)",
      notes: "sync.selfcheck test movement",
    });

    assert.ok(typeof created.id === "string", "created movement has id");
    // OUTBOUND movements are stored as negative quantities by the Go backend
    assert.equal(
      Math.abs(created.quantity),
      0.5,
      "created movement has correct quantity magnitude",
    );
    assert.equal(
      created.operator_name,
      "رضا (تست)",
      "created movement has correct operator_name",
    );

    console.log(`  ✓ POST /movements round-trip ok (id: ${created.id})`);
  } else {
    // ── Step 2 (OFFLINE): Assert graceful fallback ─────────────────────────
    let threw = false;
    try {
      await client.getItems();
    } catch {
      threw = true;
    }
    assert.ok(
      threw,
      "getItems() must throw when backend is offline (caller must handle offline fallback)",
    );
    console.log(
      "  ✓ Offline fallback verified: checkHealth()=false, getItems() throws gracefully",
    );
  }

  console.log("sync.selfcheck: ok");
}

testApiSync().catch((err: unknown) => {
  console.error("sync.selfcheck FAILED:", err);
  process.exit(1);
});
