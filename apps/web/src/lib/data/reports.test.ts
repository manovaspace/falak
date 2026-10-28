import assert from "node:assert/strict";
import { describe, it } from "node:test";
import type {
  MovementSummary,
  MovementSummaryBucket,
} from "@fryto/ops-core/api/generated";
import { countsByColumn, totalCounts } from "./reports";

const bucket = (
  start: string,
  over: Partial<MovementSummaryBucket>,
): MovementSummaryBucket => ({
  start,
  intake: 0,
  transfer: 0,
  usage: 0,
  waste: 0,
  adjust: 0,
  ...over,
});

const summary = (buckets: MovementSummaryBucket[]): MovementSummary => ({
  interval: "day",
  timezone: "UTC",
  buckets,
});

const day = (iso: string) => {
  const start = new Date(iso);
  return { start, end: new Date(start.getTime() + 24 * 60 * 60 * 1000) };
};

describe("report summary mapping", () => {
  it("places each API bucket in the chart column that contains its start", () => {
    const columns = [
      day("2026-10-01T00:00:00Z"),
      day("2026-10-02T00:00:00Z"),
      day("2026-10-03T00:00:00Z"),
    ];
    const counts = countsByColumn(
      summary([
        bucket("2026-10-01T00:00:00Z", { intake: 2, usage: 1 }),
        bucket("2026-10-03T00:00:00Z", { waste: 4, transfer: 1 }),
      ]),
      columns,
    );
    assert.deepEqual(counts, [
      { receive: 2, transfer: 0, waste: 0, consume: 1 },
      { receive: 0, transfer: 0, waste: 0, consume: 0 },
      { receive: 0, transfer: 1, waste: 4, consume: 0 },
    ]);
  });

  it("merges several buckets into one column and treats the end as exclusive", () => {
    const wide = {
      start: new Date("2026-10-01T00:00:00Z"),
      end: new Date("2026-10-02T00:00:00Z"),
    };
    const [counts] = countsByColumn(
      summary([
        bucket("2026-10-01T00:00:00Z", { intake: 1 }),
        bucket("2026-10-01T12:00:00Z", { intake: 2 }),
        bucket("2026-10-02T00:00:00Z", { intake: 9 }),
      ]),
      [wide],
    );
    assert.equal(counts?.receive, 3);
  });

  it("leaves adjustments out of the chart but keeps them in totals", () => {
    const data = summary([
      bucket("2026-10-01T00:00:00Z", { adjust: 3, waste: 1 }),
    ]);
    const [counts] = countsByColumn(data, [day("2026-10-01T00:00:00Z")]);
    assert.deepEqual(Object.keys(counts ?? {}).sort(), [
      "consume",
      "receive",
      "transfer",
      "waste",
    ]);
    assert.equal(totalCounts(data).adjust, 3);
  });

  it("returns zero counts while the summary has not loaded", () => {
    assert.deepEqual(countsByColumn(undefined, [day("2026-10-01T00:00:00Z")]), [
      { receive: 0, transfer: 0, waste: 0, consume: 0 },
    ]);
    assert.equal(totalCounts(undefined).receive, 0);
  });
});
