import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  activeFilterCount,
  dayCloseSearchFromState,
  dayCloseStateFromSearch,
} from "./day-close-url";

describe("day close list URL state", () => {
  it("reads every filter and the open record", () => {
    const state = dayCloseStateFromSearch(
      new URLSearchParams(
        "site=s1&status=closed&from=2026-12-01&to=2026-12-07&q=bar&open=d1",
      ),
    );
    assert.deepEqual(state, {
      siteId: "s1",
      status: "closed",
      from: "2026-12-01",
      to: "2026-12-07",
      search: "bar",
      open: "d1",
    });
  });

  it("drops an unknown status and a malformed date", () => {
    const state = dayCloseStateFromSearch(
      new URLSearchParams("status=pending&from=12-01"),
    );
    assert.equal(state.status, "");
    assert.equal(state.from, "");
  });

  it("clears a range that ends before it starts", () => {
    const state = dayCloseStateFromSearch(
      new URLSearchParams("from=2026-12-07&to=2026-12-01"),
    );
    assert.equal(state.from, "");
    assert.equal(state.to, "");
  });

  it("writes only the values that are set, and round-trips", () => {
    const state = dayCloseStateFromSearch(
      new URLSearchParams("site=s1&status=open"),
    );
    const text = dayCloseSearchFromState(state);
    assert.equal(text, "?site=s1&status=open");
    assert.deepEqual(dayCloseStateFromSearch(new URLSearchParams(text)), state);
    assert.equal(
      dayCloseSearchFromState({ ...state, siteId: "", status: "" }),
      "",
    );
  });

  it("counts the sheet filters but not the search or the open record", () => {
    const state = dayCloseStateFromSearch(
      new URLSearchParams("site=s1&q=x&open=d1"),
    );
    assert.equal(activeFilterCount(state), 1);
  });
});
