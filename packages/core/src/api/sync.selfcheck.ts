/** Runnable, offline assert check for the typed Inventory API client. */
import assert from "node:assert/strict";
import { OpsApiClient } from "./client";

async function checkApiSync(): Promise<void> {
  const requests: string[] = [];
  const fixtures: Record<string, unknown> = {
    "/categories": { items: [], page: 1, page_size: 50, total: 0 },
    "/locations": { items: [], page: 1, page_size: 50, total: 0 },
    "/items": { items: [], page: 1, page_size: 50, total: 0 },
  };
  const client = new OpsApiClient(async (path) => {
    requests.push(path);
    const body = fixtures[new URL(path, "http://falak-api.invalid").pathname];
    if (!body) return Response.json({ message: "not found" }, { status: 404 });
    return Response.json(body);
  });
  const snapshot = await client.getInventorySnapshot();
  assert.equal(snapshot.items.length, 0);
  assert.deepEqual(
    requests.map((path) => new URL(path, "http://falak-api.invalid").pathname),
    ["/categories", "/locations", "/items"],
  );
  for (const path of requests) {
    const query = new URL(path, "http://falak-api.invalid").searchParams;
    assert.equal(query.get("page"), "1");
    assert.equal(query.get("page_size"), "50");
  }
}

checkApiSync().catch((error: unknown) => {
  console.error("sync.selfcheck FAILED:", error);
  process.exit(1);
});
