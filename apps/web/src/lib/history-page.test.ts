import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  type DateRange,
  isTransactionInDateRange,
  updateDateRangeFrom,
  updateDateRangeTo,
} from "./date-filter";
import {
  type ActivityFilter,
  ALL_FILTER_VALUE,
  filterTransactions,
  type Transaction,
} from "./store";

describe("History page operations, sorting, and pagination integration", () => {
  const mockTransactions: Transaction[] = [
    {
      id: "tx-1",
      type: "receive",
      userId: "user-1",
      createdAt: "2026-10-20T08:00:00.000Z",
      lines: [{ itemId: "item-1", quantity: 10, to: "loc-1" }],
    },
    {
      id: "tx-2",
      type: "transfer",
      userId: "user-2",
      createdAt: "2026-10-21T10:00:00.000Z",
      lines: [{ itemId: "item-2", quantity: 5, from: "loc-1", to: "loc-2" }],
    },
    {
      id: "tx-3",
      type: "waste",
      userId: "user-1",
      createdAt: "2026-10-22T14:30:00.000Z",
      lines: [{ itemId: "item-1", quantity: 2, from: "loc-1" }],
    },
    {
      id: "tx-4",
      type: "consume",
      userId: "user-2",
      createdAt: "2026-10-23T09:15:00.000Z",
      lines: [{ itemId: "item-2", quantity: 3, from: "loc-2" }],
    },
    {
      id: "tx-5",
      type: "adjust",
      userId: "user-1",
      createdAt: "2026-10-23T18:45:00.000Z",
      lines: [{ itemId: "item-1", quantity: 1, to: "loc-1" }],
    },
  ];

  describe("Sorting by date listed descending", () => {
    it("sorts transactions with newest first", () => {
      const sorted = [...mockTransactions].sort((a, b) => {
        const timeA = new Date(a.createdAt).getTime();
        const timeB = new Date(b.createdAt).getTime();
        return timeB - timeA;
      });

      assert.equal(sorted[0]?.id, "tx-5"); // 2026-10-23T18:45:00.000Z
      assert.equal(sorted[1]?.id, "tx-4"); // 2026-10-23T09:15:00.000Z
      assert.equal(sorted[2]?.id, "tx-3"); // 2026-10-22T14:30:00.000Z
      assert.equal(sorted[3]?.id, "tx-2"); // 2026-10-21T10:00:00.000Z
      assert.equal(sorted[4]?.id, "tx-1"); // 2026-10-20T08:00:00.000Z
    });
  });

  describe("Combining date range with category, item, and user filters", () => {
    it("filters transactions by specific date range", () => {
      const range: DateRange = { from: "2026-10-21", to: "2026-10-22" };
      const matched = mockTransactions.filter((tx) =>
        isTransactionInDateRange(tx.createdAt, range),
      );

      assert.equal(matched.length, 2);
      assert.deepEqual(
        matched.map((tx) => tx.id),
        ["tx-2", "tx-3"],
      );
    });

    it("filters by date range AND operation type", () => {
      const range: DateRange = { from: "2026-10-20", to: "2026-10-23" };
      const filter: ActivityFilter = {
        type: "receive",
        itemIds: [],
        userId: ALL_FILTER_VALUE,
      };

      const typeFiltered = filterTransactions(mockTransactions, filter);
      const fullyFiltered = typeFiltered.filter((tx) =>
        isTransactionInDateRange(tx.createdAt, range),
      );

      assert.equal(fullyFiltered.length, 1);
      assert.equal(fullyFiltered[0]?.id, "tx-1");
    });

    it("filters by date range AND item id", () => {
      const range: DateRange = { from: "2026-10-20", to: "2026-10-23" };
      const filter: ActivityFilter = {
        type: ALL_FILTER_VALUE,
        itemIds: ["item-1"],
        userId: ALL_FILTER_VALUE,
      };

      const itemFiltered = filterTransactions(mockTransactions, filter);
      const fullyFiltered = itemFiltered.filter((tx) =>
        isTransactionInDateRange(tx.createdAt, range),
      );

      assert.equal(fullyFiltered.length, 3);
      assert.deepEqual(
        fullyFiltered.map((tx) => tx.id),
        ["tx-1", "tx-3", "tx-5"],
      );
    });

    it("filters by date range AND user id", () => {
      const range: DateRange = { from: "2026-10-20", to: "2026-10-23" };
      const filter: ActivityFilter = {
        type: ALL_FILTER_VALUE,
        itemIds: [],
        userId: "user-2",
      };

      const userFiltered = filterTransactions(mockTransactions, filter);
      const fullyFiltered = userFiltered.filter((tx) =>
        isTransactionInDateRange(tx.createdAt, range),
      );

      assert.equal(fullyFiltered.length, 2);
      assert.deepEqual(
        fullyFiltered.map((tx) => tx.id),
        ["tx-2", "tx-4"],
      );
    });
  });

  describe("Item list filter", () => {
    const base: ActivityFilter = {
      type: ALL_FILTER_VALUE,
      itemIds: [],
      userId: ALL_FILTER_VALUE,
    };

    it("empty itemIds matches every transaction", () => {
      const matched = filterTransactions(mockTransactions, base);
      assert.deepEqual(
        matched.map((tx) => tx.id),
        ["tx-1", "tx-2", "tx-3", "tx-4", "tx-5"],
      );
    });

    it("itemIds matches transactions with any selected item", () => {
      const both = filterTransactions(mockTransactions, {
        ...base,
        itemIds: ["item-1", "item-2"],
      });
      assert.deepEqual(
        both.map((tx) => tx.id),
        ["tx-1", "tx-2", "tx-3", "tx-4", "tx-5"],
      );

      const second = filterTransactions(mockTransactions, {
        ...base,
        itemIds: ["item-2"],
      });
      assert.deepEqual(
        second.map((tx) => tx.id),
        ["tx-2", "tx-4"],
      );
    });

    it("itemIds combines with type and user", () => {
      const byType = filterTransactions(mockTransactions, {
        ...base,
        itemIds: ["item-1"],
        type: "receive",
      });
      assert.deepEqual(
        byType.map((tx) => tx.id),
        ["tx-1"],
      );

      const byUser = filterTransactions(mockTransactions, {
        ...base,
        itemIds: ["item-1"],
        userId: "user-2",
      });
      assert.deepEqual(byUser, []);
    });
  });

  describe("Pagination calculations", () => {
    it("slices correctly by page size and computes total pages", () => {
      const PAGE_SIZE = 2;
      const totalPages = Math.ceil(mockTransactions.length / PAGE_SIZE); // 5 items / 2 = 3 pages
      assert.equal(totalPages, 3);

      const page1 = mockTransactions.slice(0, PAGE_SIZE);
      assert.equal(page1.length, 2);
      assert.equal(page1[0]?.id, "tx-1");
      assert.equal(page1[1]?.id, "tx-2");

      const page2 = mockTransactions.slice(PAGE_SIZE, PAGE_SIZE * 2);
      assert.equal(page2.length, 2);
      assert.equal(page2[0]?.id, "tx-3");
      assert.equal(page2[1]?.id, "tx-4");

      const page3 = mockTransactions.slice(PAGE_SIZE * 2, PAGE_SIZE * 3);
      assert.equal(page3.length, 1);
      assert.equal(page3[0]?.id, "tx-5");
    });
  });

  describe("From/To reactive update workflow", () => {
    it("mirrors user input behavior seamlessly", () => {
      // Step 1: User starts with today
      let range: DateRange = { from: "2026-10-23", to: "2026-10-23" };

      // Step 2: User changes from to an earlier date -> 'to' is untouched
      range = updateDateRangeFrom(range, "2026-10-15");
      assert.deepEqual(range, { from: "2026-10-15", to: "2026-10-23" });

      // Step 3: User clears 'to'
      range = updateDateRangeTo(range, undefined);
      assert.deepEqual(range, { from: "2026-10-15", to: undefined });

      // Step 4: User updates from while to is empty -> 'to' is auto-set to 'from'
      range = updateDateRangeFrom(range, "2026-10-18");
      assert.deepEqual(range, { from: "2026-10-18", to: "2026-10-18" });

      // Step 5: User updates from to a date after 'to' -> 'to' is auto-advanced to match
      range = updateDateRangeFrom(range, "2026-10-28");
      assert.deepEqual(range, { from: "2026-10-28", to: "2026-10-28" });
    });
  });

  describe("History page header actions hygiene", () => {
    it("does not render reports button in ActivityPage", async () => {
      const fs = await import("node:fs");
      const path = await import("node:path");
      const activityPagePath = path.resolve(
        __dirname,
        "../components/ActivityPage.tsx",
      );
      const content = fs.readFileSync(activityPagePath, "utf-8");

      assert.equal(
        content.includes("onNavigateReports"),
        false,
        "ActivityPage must not have onNavigateReports prop",
      );
      assert.equal(
        content.includes('{t("reports")}'),
        false,
        "ActivityPage must not render reports button in header",
      );
    });

    it("does not render misplaced back button in EntityBrowser primaryAction", async () => {
      const fs = await import("node:fs");
      const path = await import("node:path");
      const activityPagePath = path.resolve(
        __dirname,
        "../components/ActivityPage.tsx",
      );
      const content = fs.readFileSync(activityPagePath, "utf-8");

      assert.equal(
        content.includes("primaryAction="),
        false,
        "ActivityPage must not render primaryAction in EntityBrowser",
      );
      assert.equal(
        content.includes("page-back"),
        false,
        "ActivityPage root view must not render a back button",
      );
    });

    it("visually collapses duplicate body heading and renders transaction count in resultMeta", async () => {
      const fs = await import("node:fs");
      const path = await import("node:path");
      const activityPagePath = path.resolve(
        __dirname,
        "../components/ActivityPage.tsx",
      );
      const content = fs.readFileSync(activityPagePath, "utf-8");

      assert.equal(
        content.includes("[&>div:first-child]:sr-only"),
        true,
        "ActivityPage must visually collapse duplicate body heading with sr-only",
      );
      assert.equal(
        content.includes("resultMeta="),
        true,
        "ActivityPage must render transaction count in resultMeta slot",
      );
    });
  });
});
