import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  filterPartyRowsByStatus,
  partyListSearch,
  partyListStateFromSearch,
  partyStatusFromParam,
} from "./party-list-url";

describe("party list URL state", () => {
  it("reads q, status and open, with defaults for anything missing or unknown", () => {
    assert.deepEqual(partyListStateFromSearch(""), {
      q: "",
      status: "all",
      open: null,
    });
    assert.deepEqual(
      partyListStateFromSearch("?q=%20ali%20&status=inactive&open=acc-1"),
      { q: "ali", status: "inactive", open: "acc-1" },
    );
    assert.deepEqual(partyListStateFromSearch("status=bogus&open=%20"), {
      q: "",
      status: "all",
      open: null,
    });
  });

  it("treats only active and inactive as status values", () => {
    assert.equal(partyStatusFromParam("active"), "active");
    assert.equal(partyStatusFromParam("inactive"), "inactive");
    assert.equal(partyStatusFromParam("all"), "all");
    assert.equal(partyStatusFromParam(null), "all");
    assert.equal(partyStatusFromParam("ACTIVE"), "all");
  });

  it("writes only non-default values and drops the ones that return to default", () => {
    assert.equal(
      partyListSearch({ q: "", status: "all", open: null }).toString(),
      "",
    );
    assert.equal(
      partyListSearch({
        q: " bank ",
        status: "active",
        open: "acc-2",
      }).toString(),
      "q=bank&status=active&open=acc-2",
    );
    const current = new URLSearchParams(
      "q=old&status=active&open=acc-2&page=3",
    );
    assert.equal(
      partyListSearch({ q: "", status: "all", open: null }, current).toString(),
      "page=3",
    );
  });

  it("keeps the state it wrote when read back", () => {
    const state = { q: "ali", status: "inactive" as const, open: "acc-9" };
    assert.deepEqual(
      partyListStateFromSearch(partyListSearch(state).toString()),
      state,
    );
  });
});

describe("filterPartyRowsByStatus", () => {
  const rows = [
    { id: "a", isActive: true },
    { id: "b", isActive: false },
  ];

  it("keeps every row for all, and only matching rows otherwise", () => {
    assert.deepEqual(filterPartyRowsByStatus(rows, "all"), rows);
    assert.deepEqual(
      filterPartyRowsByStatus(rows, "active").map((row) => row.id),
      ["a"],
    );
    assert.deepEqual(
      filterPartyRowsByStatus(rows, "inactive").map((row) => row.id),
      ["b"],
    );
  });
});
