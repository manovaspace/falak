/** Runnable, offline assert test for the Go Fiber API sync client. */
import assert from "node:assert/strict";

import {
  OpsApiClient,
  type ApiInventoryItem,
  type ApiStockMovement,
} from "./client";

async function testApiSync(): Promise<void> {
  const originalFetch = globalThis.fetch;
  const requests: Array<{ url: string; init?: RequestInit }> = [];
  const item = {
    item_id: "item-1",
    location_id: "location-1",
    item_name_fa: "نمونه",
    item_name_en: "Sample",
    unit: "kg",
    min_threshold: 1,
    target_stock: 5,
    current_stock: 3,
    stock_status: "NORMAL",
    last_movement_at: "2026-01-01T00:00:00Z",
  } satisfies ApiInventoryItem;
  const movement = {
    id: "movement-1",
    item_id: item.item_id,
    location_id: item.location_id,
    movement_type: "INBOUND",
    quantity: 2,
    operator_id: "op-test",
    operator_name: "Test Operator",
    created_at: "2026-01-01T00:00:00Z",
  } satisfies ApiStockMovement;

  globalThis.fetch = async (input, init) => {
    const url = String(input);
    requests.push({ url, init });

    if (url.endsWith("/health")) {
      return Response.json({
        status: "ok",
        service: "test",
        timestamp: "",
        inMemory: true,
      });
    }
    if (url.endsWith("/items")) return Response.json([item]);
    if (url.endsWith("/movements") && init?.method === "POST") {
      const request = JSON.parse(String(init.body)) as Record<string, unknown>;
      return Response.json({
        ...movement,
        ...request,
        id: "created-movement",
        quantity: -Number(request.quantity),
      });
    }
    if (url.endsWith("/movements")) return Response.json([movement]);

    throw new Error(`Unexpected selfcheck request: ${url}`);
  };

  try {
    const client = new OpsApiClient("http://localhost:16000/api/v1");
    assert.equal(await client.checkHealth(), true, "health endpoint is healthy");

    const items = await client.getItems();
    assert.equal(items.length, 1, "getItems() returns the mocked item");
    assert.equal(items[0]?.item_id, item.item_id, "item DTO is preserved");

    const movements = await client.getMovements();
    assert.equal(
      movements.length,
      1,
      "getMovements() returns the mocked movement",
    );
    assert.equal(movements[0]?.id, movement.id, "movement DTO is preserved");

    const created = await client.createMovement({
      item_id: item.item_id,
      location_id: item.location_id,
      movement_type: "OUTBOUND",
      quantity: 0.5,
      operator_id: "op-test",
      operator_name: "Test Operator",
      notes: "sync.selfcheck test movement",
    });
    assert.equal(
      created.id,
      "created-movement",
      "created movement is returned",
    );
    assert.equal(created.movement_type, "OUTBOUND", "POST payload is sent");
    assert.equal(
      Math.abs(created.quantity),
      0.5,
      "movement quantity is preserved",
    );
    assert.equal(
      created.operator_name,
      "Test Operator",
      "operator name is preserved",
    );
    assert.equal(requests.length, 4, "only mocked requests were made");
    assert.ok(
      requests.every(({ url }) => url.startsWith("http://localhost:16000/")),
    );
    const postRequest = requests[3];
    assert.ok(postRequest, "movement creation issues a fourth request");
    assert.equal(
      postRequest.init?.method,
      "POST",
      "movement creation uses POST",
    );
    assert.deepEqual(JSON.parse(String(postRequest.init?.body)), {
      item_id: item.item_id,
      location_id: item.location_id,
      movement_type: "OUTBOUND",
      quantity: 0.5,
      operator_id: "op-test",
      operator_name: "Test Operator",
      notes: "sync.selfcheck test movement",
    });

    console.log("sync.selfcheck: ok (mocked HTTP; no network or backend writes)");
  } finally {
    globalThis.fetch = originalFetch;
  }
}

testApiSync().catch((err: unknown) => {
  console.error("sync.selfcheck FAILED:", err);
  process.exit(1);
});
