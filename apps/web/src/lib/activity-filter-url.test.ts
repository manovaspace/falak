import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  ACTIVITY_QUERY_KEYS,
  type ActivityQuery,
  dropUnknownItemIds,
  parseActivityQuery,
  serializeActivityQuery,
} from "./activity-filter-url";
import { defaultActivityFilter } from "./store";

const defaultQuery: ActivityQuery = {
  filter: { ...defaultActivityFilter, itemIds: [] },
  dateRange: { from: "", to: undefined },
};

describe("activity filter URL", () => {
  it("serializes defaults to an empty string", () => {
    assert.equal(serializeActivityQuery(defaultQuery), "");
  });

  it("parses empty params to defaults", () => {
    assert.deepEqual(parseActivityQuery(new URLSearchParams("")), defaultQuery);
  });

  it("round-trips a query with every field set", () => {
    const query: ActivityQuery = {
      filter: {
        types: ["waste", "consume"],
        categoryId: "cat-1",
        locationId: "loc-3",
        reasonId: "spoiled",
        itemIds: ["item-a", "item-b"],
        userId: "user-9",
      },
      dateRange: { from: "2026-10-20", to: "2026-10-22" },
    };
    const serialized = serializeActivityQuery(query);
    assert.ok(!serialized.startsWith("?"));
    assert.deepEqual(
      parseActivityQuery(new URLSearchParams(serialized)),
      query,
    );
  });

  it("omits params that equal defaults", () => {
    const serialized = serializeActivityQuery({
      ...defaultQuery,
      filter: { ...defaultQuery.filter, types: ["receive"] },
    });
    assert.equal(serialized, "type=receive");
  });

  it("deduplicates and drops empty item segments", () => {
    const parsed = parseActivityQuery(new URLSearchParams("items=a,a,,b,"));
    assert.deepEqual(parsed.filter.itemIds, ["a", "b"]);
  });

  it("drops unknown and repeated types", () => {
    const parsed = parseActivityQuery(
      new URLSearchParams("type=bogus,waste,waste,adjust"),
    );
    assert.deepEqual(parsed.filter.types, ["waste", "adjust"]);
    assert.deepEqual(
      parseActivityQuery(new URLSearchParams("type=bogus")).filter.types,
      [],
    );
  });

  it("round-trips the all-time range and ignores dates alongside it", () => {
    const parsed = parseActivityQuery(
      new URLSearchParams("range=all&from=2026-10-20&to=2026-10-21"),
    );
    assert.deepEqual(parsed.dateRange, { from: "", all: true });
    assert.equal(serializeActivityQuery(parsed), "range=all");
  });

  it("ignores malformed dates", () => {
    const parsed = parseActivityQuery(new URLSearchParams("from=abc"));
    assert.equal(parsed.dateRange.from, "");
  });

  it("repairs to without from and inverted ranges", () => {
    const onlyTo = parseActivityQuery(new URLSearchParams("to=2026-10-20"));
    assert.deepEqual(onlyTo.dateRange, { from: "", to: undefined });

    const inverted = parseActivityQuery(
      new URLSearchParams("from=2026-10-22&to=2026-10-20"),
    );
    assert.deepEqual(inverted.dateRange, {
      from: "2026-10-22",
      to: "2026-10-22",
    });
  });

  it("percent-encodes ids containing commas and round-trips them", () => {
    const query: ActivityQuery = {
      filter: { ...defaultQuery.filter, itemIds: ["a,b", "c d", "e"] },
      dateRange: { from: "" },
    };
    const serialized = serializeActivityQuery(query);
    const raw = new URLSearchParams(serialized).get("items");
    assert.equal(raw, "a%2Cb,c%20d,e");
    assert.deepEqual(
      parseActivityQuery(new URLSearchParams(serialized)).filter.itemIds,
      ["a,b", "c d", "e"],
    );
  });

  it("skips item ids with malformed escapes", () => {
    const parsed = parseActivityQuery(new URLSearchParams("items=%E0%A4%A,ok"));
    assert.deepEqual(parsed.filter.itemIds, ["ok"]);
  });

  it("dropUnknownItemIds keeps only ids present in items, preserving order", () => {
    const items = [{ id: "a" }, { id: "b" }, { id: "c" }];
    assert.deepEqual(dropUnknownItemIds(["c", "x", "a"], items), ["c", "a"]);
  });

  it("lists every key the serializer can write so the route can clear them", () => {
    const everything: ActivityQuery = {
      filter: {
        ...defaultActivityFilter,
        types: ["waste"],
        categoryId: "c1",
        itemIds: ["i1"],
        userId: "u1",
        locationId: "l1",
        reasonId: "spoiled",
      },
      dateRange: { from: "2026-10-01", to: "2026-10-02" },
    };
    const written = [
      ...new URLSearchParams(serializeActivityQuery(everything)).keys(),
      ...new URLSearchParams(
        serializeActivityQuery({
          ...defaultQuery,
          dateRange: { all: true, from: "" },
        }),
      ).keys(),
    ];
    for (const key of written) {
      assert.ok(
        (ACTIVITY_QUERY_KEYS as readonly string[]).includes(key),
        `${key} is missing from ACTIVITY_QUERY_KEYS`,
      );
    }
    assert.equal(new Set(written).size, ACTIVITY_QUERY_KEYS.length);
  });
});
