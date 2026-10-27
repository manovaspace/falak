import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { balanceKey } from "@fryto/ops-core";
import { createDemoStore } from "./demo-seed";
import { stockAlerts } from "./store";

const now = new Date("2026-10-27T18:00:00");

describe("demo seed", () => {
  it("derives every balance from the ledger", () => {
    const store = createDemoStore(now);
    const replayed: Record<string, number> = {};
    for (const transaction of store.transactions) {
      for (const line of transaction.lines) {
        if (line.from) {
          const key = balanceKey(line.itemId, line.from);
          replayed[key] = (replayed[key] ?? 0) - line.quantity;
        }
        if (line.to) {
          const key = balanceKey(line.itemId, line.to);
          replayed[key] = (replayed[key] ?? 0) + line.quantity;
        }
      }
    }
    for (const [key, value] of Object.entries(store.balances)) {
      assert.ok(
        Math.abs((replayed[key] ?? 0) - value) < 0.001,
        `${key}: ${value} != ${replayed[key]}`,
      );
      assert.ok(value >= 0, `${key} is negative`);
    }
  });

  it("covers every movement type and one flagged entry", () => {
    const store = createDemoStore(now);
    const types = new Set(store.transactions.map((t) => t.type));
    assert.deepEqual([...types].sort(), [
      "adjust",
      "consume",
      "receive",
      "transfer",
      "waste",
    ]);
    assert.equal(store.transactions.filter((t) => t.flagged).length, 1);
    const sorted = [...store.transactions].sort((a, b) =>
      b.createdAt.localeCompare(a.createdAt),
    );
    assert.deepEqual(store.transactions, sorted);
    assert.ok(
      store.transactions.every((t) => t.createdAt <= now.toISOString()),
    );
  });

  it("shows a mix of healthy, low, and out-of-stock items", () => {
    const alerts = stockAlerts(createDemoStore(now));
    assert.deepEqual(
      alerts.out.map((item) => item.id),
      ["i11"],
    );
    assert.ok(alerts.low.length >= 3 && alerts.low.length <= 5);
  });

  it("references only known users, items, locations, and reasons", () => {
    const store = createDemoStore(now);
    const ids = (entries: { id: string }[]) =>
      new Set(entries.map((entry) => entry.id));
    const users = ids(store.users);
    const items = ids(store.items);
    const locations = ids(store.locations);
    const reasons = ids(store.reasons);
    for (const transaction of store.transactions) {
      assert.ok(users.has(transaction.userId));
      for (const line of transaction.lines) {
        assert.ok(items.has(line.itemId));
        if (line.from) assert.ok(locations.has(line.from));
        if (line.to) assert.ok(locations.has(line.to));
        if (line.reasonId) assert.ok(reasons.has(line.reasonId));
      }
    }
    for (const receipt of store.receipts) {
      assert.ok(users.has(receipt.uploaderSubject));
      assert.ok(receipt.payerId && users.has(receipt.payerId));
      assert.ok(receipt.amount > 0);
    }
  });

  it("is deterministic for the same moment", () => {
    assert.deepEqual(createDemoStore(now), createDemoStore(now));
  });
});
