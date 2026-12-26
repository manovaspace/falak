import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  ALL_STATUSES,
  activeFilterCount,
  blankLeavesToggleApplies,
  DEFAULT_FILTERS,
  listQuery,
  registerFiltersFromSearch,
  registerFiltersToSearch,
  statusesFor,
  switchDirection,
} from "./register-query";

describe("cheque register defaults", () => {
  it("opens the issued tab with every status and hides blank leaves by default", () => {
    assert.equal(DEFAULT_FILTERS.direction, "issued");
    assert.equal(DEFAULT_FILTERS.status, ALL_STATUSES);
    assert.equal(DEFAULT_FILTERS.showBlankLeaves, false);
    assert.equal(activeFilterCount(DEFAULT_FILTERS), 0);
  });

  it("omits status and sends exclude_blank=true on the default issued list", () => {
    const query = listQuery(DEFAULT_FILTERS, 1);
    assert.equal("status" in query, false);
    assert.equal(query.direction, "issued");
    assert.equal(query.exclude_blank, true);
    assert.equal(query.page, 1);
  });

  it("omits exclude_blank when showing blank leaves, viewing drafted, viewing a book, or on received", () => {
    assert.equal(
      "exclude_blank" in
        listQuery({ ...DEFAULT_FILTERS, showBlankLeaves: true }, 1),
      false,
    );
    assert.equal(
      "exclude_blank" in
        listQuery({ ...DEFAULT_FILTERS, status: "drafted" }, 1),
      false,
    );
    assert.equal(
      "exclude_blank" in listQuery({ ...DEFAULT_FILTERS, bookId: "book-1" }, 1),
      false,
    );
    assert.equal(
      "exclude_blank" in
        listQuery({ ...DEFAULT_FILTERS, direction: "received" }, 1),
      false,
    );
    assert.equal(
      blankLeavesToggleApplies({
        direction: "received",
        status: ALL_STATUSES,
        bookId: null,
      }),
      false,
    );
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
        showBlankLeaves: false,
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

  it("counts status, account, dates, book, search, sort and active showBlankLeaves, but not the direction", () => {
    const filters = {
      ...DEFAULT_FILTERS,
      direction: "received" as const,
      dueFrom: "2026-12-01",
      bookId: "book-1",
      search: "ali",
      sort: "newest" as const,
      showBlankLeaves: true,
    };
    assert.equal(activeFilterCount(filters), 4);
    assert.equal(
      activeFilterCount({ ...DEFAULT_FILTERS, showBlankLeaves: true }),
      1,
    );
  });
});

describe("URL serialization", () => {
  it("omits defaults and preserves open sheet id when serializing", () => {
    assert.equal(registerFiltersToSearch(DEFAULT_FILTERS).toString(), "");
    assert.equal(
      registerFiltersToSearch(DEFAULT_FILTERS, "ch-9").toString(),
      "open=ch-9",
    );
    assert.equal(
      registerFiltersToSearch(
        { ...DEFAULT_FILTERS, showBlankLeaves: true },
        "ch-9",
      ).toString(),
      "show_blank=1&open=ch-9",
    );
    assert.equal(
      registerFiltersToSearch(
        {
          direction: "received",
          status: "confirmed",
          moneyAccountId: "acc-1",
          dueFrom: "2026-12-01",
          dueTo: "2026-12-31",
          bookId: "book-1",
          search: " 123 ",
          sort: "amount_desc",
          showBlankLeaves: true,
        },
        "ch-9",
      ).toString(),
      "direction=received&status=confirmed&account=acc-1&book=book-1&due_from=2026-12-01&due_to=2026-12-31&q=123&sort=amount_desc&open=ch-9",
    );
  });

  it("parses valid params and drops invalid or direction-mismatched values", () => {
    assert.deepEqual(
      registerFiltersFromSearch(
        "direction=received&status=confirmed&account=acc-1&book=book-1&due_from=2026-12-01&due_to=bad&q=ali&sort=oldest&show_blank=1",
      ),
      {
        direction: "received",
        status: "confirmed",
        moneyAccountId: "acc-1",
        dueFrom: "2026-12-01",
        dueTo: null,
        bookId: "book-1",
        search: "ali",
        sort: "oldest",
        showBlankLeaves: true,
      },
    );
    assert.deepEqual(
      registerFiltersFromSearch(
        "direction=received&status=drafted&sort=unknown",
      ),
      {
        ...DEFAULT_FILTERS,
        direction: "received",
      },
    );
    assert.deepEqual(
      registerFiltersFromSearch("direction=bogus"),
      DEFAULT_FILTERS,
    );
  });
});
