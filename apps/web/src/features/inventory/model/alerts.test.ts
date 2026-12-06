import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { ALERT_PAGE_SIZE, alertItemsQuery, nextAlertPage } from "./alerts";

describe("alertItemsQuery", () => {
  it("requests one page of one alert group, active items only", () => {
    assert.deepEqual(alertItemsQuery("out", 3), {
      page: 3,
      page_size: ALERT_PAGE_SIZE,
      sort: "name_asc",
      status: "out",
      is_active: true,
    });
  });

  it("keeps the low group on its own status and omits blank search", () => {
    const query = alertItemsQuery("low", 1);
    assert.equal(query.status, "low");
    assert.equal("q" in query, false);
    assert.equal("location_id" in query, false);
    assert.equal("in_stock" in query, false);
  });
});

describe("nextAlertPage", () => {
  it("returns undefined before the first page exists", () => {
    assert.equal(nextAlertPage([]), undefined);
  });

  it("asks for the next page while loaded rows are below the total", () => {
    const first = { items: Array(20).fill({}), total: 45 };
    assert.equal(nextAlertPage([first]), 2);
    assert.equal(nextAlertPage([first, first]), 3);
  });

  it("stops once every row of the total is loaded", () => {
    const full = { items: Array(20).fill({}), total: 40 };
    const last = { items: Array(20).fill({}), total: 40 };
    assert.equal(nextAlertPage([full, last]), undefined);
  });

  it("stops on an empty page so a shrinking total cannot loop", () => {
    assert.equal(nextAlertPage([{ items: [], total: 40 }]), undefined);
  });

  it("stops after 10 loaded pages", () => {
    const onePage = { items: Array(20).fill({}), total: 1000 };
    assert.equal(nextAlertPage(Array(9).fill(onePage)), 10);
    assert.equal(nextAlertPage(Array(10).fill(onePage)), undefined);
  });
});
