import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  ALL_STATUSES,
  activeFilterCount,
  DEFAULT_FILTERS,
  listQuery,
  statusesFor,
  switchDirection,
} from "./register-query";

describe("cheque register defaults", () => {
  it("opens the issued tab with every status", () => {
    assert.equal(DEFAULT_FILTERS.direction, "issued");
    assert.equal(DEFAULT_FILTERS.status, ALL_STATUSES);
    assert.equal(activeFilterCount(DEFAULT_FILTERS), 0);
  });

  it("omits the status parameter while the filter is All statuses", () => {
    const query = listQuery(DEFAULT_FILTERS, 1);
    assert.equal("status" in query, false);
    assert.equal(query.direction, "issued");
    assert.equal(query.page, 1);
  });

  it("offers the issued and received status lists from the flow spec", () => {
    assert.deepEqual(statusesFor("issued"), [
      "drafted",
      "registered",
      "delivered",
      "cleared",
      "bounced",
      "cancelled",
      "returned",
    ]);
    assert.deepEqual(statusesFor("received"), [
      "received",
      "confirmed",
      "deposited",
      "cleared",
      "bounced",
      "transferred",
      "returned",
    ]);
  });
});

describe("switching the tab", () => {
  it("keeps a status the new direction also has", () => {
    const filters = { ...DEFAULT_FILTERS, status: "cleared" as const };
    const next = switchDirection(filters, "received");
    assert.equal(next.direction, "received");
    assert.equal(next.status, "cleared");
  });

  it("resets a status the new direction does not have to All statuses", () => {
    const filters = { ...DEFAULT_FILTERS, status: "registered" as const };
    const next = switchDirection(filters, "received");
    assert.equal(next.status, ALL_STATUSES);
    assert.equal(listQuery(next, 1).status, undefined);
  });

  it("returns the same filters when the tab does not change", () => {
    assert.equal(switchDirection(DEFAULT_FILTERS, "issued"), DEFAULT_FILTERS);
  });
});

describe("list query and filter count", () => {
  it("maps each set filter to its API parameter", () => {
    const query = listQuery(
      {
        direction: "received",
        status: "confirmed",
        moneyAccountId: "acc-1",
        dueFrom: "2026-12-01",
        dueTo: "2026-12-31",
        bookId: "book-1",
        search: " 1234 ",
        sort: "amount_desc",
      },
      2,
      50,
    );
    assert.deepEqual(query, {
      page: 2,
      page_size: 50,
      direction: "received",
      status: "confirmed",
      money_account_id: "acc-1",
      cheque_book_id: "book-1",
      due_from: "2026-12-01",
      due_to: "2026-12-31",
      q: "1234",
      sort: "amount_desc",
    });
  });

  it("counts status, account, dates, book, search and sort, but not the direction", () => {
    const filters = {
      ...DEFAULT_FILTERS,
      direction: "received" as const,
      dueFrom: "2026-12-01",
      bookId: "book-1",
      search: "ali",
      sort: "newest" as const,
    };
    assert.equal(activeFilterCount(filters), 4);
  });
});
