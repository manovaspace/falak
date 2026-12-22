import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { RowList } from "@manovaspace/ui";
import { PartyRowsSkeleton } from "../features/finance/PartyRows";
import { messages } from "../lib/i18n";
import { cleanup, renderWithProviders, screen } from "../test/render";
import { ActivityRowSkeleton, MobileRowsSkeleton } from "./loading/Skeletons";

describe("skeletons row rendering", () => {
  afterEach(() => cleanup());

  it("keeps the loading status outside the hidden PartyRowsSkeleton list", () => {
    const { container } = renderWithProviders(<PartyRowsSkeleton rows={2} />);

    assert.equal(screen.getByRole("status").textContent, messages.fa.loading);

    const list = container.querySelector('[data-slot="row-list"]');
    assert.ok(list);
    assert.equal(list.getAttribute("aria-hidden"), "true");
    assert.equal(list.querySelector('[role="status"]'), null);
  });

  it("renders MobileRowsSkeleton as a flush RowList with hidden Row placeholders", () => {
    const { container } = renderWithProviders(<MobileRowsSkeleton rows={3} />);

    assert.ok(screen.getByText(messages.fa.loading));

    const list = container.querySelector(
      '[data-slot="row-list"][data-variant="flush"]',
    );
    assert.ok(list);
    assert.equal(list.tagName, "UL");

    const rows = list.querySelectorAll('[data-slot="row"]');
    assert.equal(rows.length, 3);
    for (const row of rows) {
      assert.equal(row.getAttribute("aria-hidden"), "true");
    }
  });

  it("renders ActivityRowSkeleton as a Row with leading icon slot and no chevron", () => {
    const { container } = renderWithProviders(
      <RowList>
        <ActivityRowSkeleton />
      </RowList>,
    );

    const list = container.querySelector('[data-slot="row-list"]');
    assert.ok(list);

    const row = list.querySelector('[data-slot="row"]');
    assert.ok(row);
    assert.equal(row.getAttribute("aria-hidden"), "true");
    assert.ok(row.querySelector('[data-slot="row-leading"]'));
    assert.equal(row.querySelector('[data-slot="row-chevron"]'), null);
  });
});
