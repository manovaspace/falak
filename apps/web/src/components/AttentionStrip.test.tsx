import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import type { AttentionEntry } from "../lib/attention";
import { messages } from "../lib/i18n";
import { cleanup, renderWithProviders, screen, within } from "../test/render";
import AttentionStrip from "./AttentionStrip";

const entries: AttentionEntry[] = [
  {
    key: "out",
    labelKey: "outOfStockItems",
    count: 0,
    href: "/inventory/items?filter=out",
  },
  {
    key: "low",
    labelKey: "lowStockItems",
    count: 12,
    href: "/inventory/items?filter=low",
  },
  {
    key: "unpaid",
    labelKey: "unpaidExpenses",
    count: 3,
    href: "/finance/expenses?status=unpaid",
  },
];

describe("AttentionStrip", () => {
  afterEach(() => cleanup());

  it("renders nothing when every count is zero", () => {
    const { container } = renderWithProviders(
      <AttentionStrip
        entries={[
          { key: "out", labelKey: "outOfStockItems", count: 0, href: "/x" },
        ]}
      />,
    );
    assert.equal(container.firstChild, null);
    assert.equal(screen.queryByRole("link"), null);
  });

  it("renders nothing when there are no entries", () => {
    const { container } = renderWithProviders(<AttentionStrip entries={[]} />);
    assert.equal(container.firstChild, null);
    assert.equal(screen.queryByRole("link"), null);
  });

  it("renders one tappable row per non-zero entry with its href", () => {
    renderWithProviders(<AttentionStrip entries={entries} />);

    const region = screen.getByRole("region", {
      name: messages.fa.needsAttention,
    });
    const list = within(region).getByRole("list");
    const items = within(list).getAllByRole("listitem");
    assert.equal(items.length, 2);

    const links = within(region).getAllByRole("link");
    assert.deepEqual(
      links.map((link) => link.getAttribute("href")),
      ["/inventory/items?filter=low", "/finance/expenses?status=unpaid"],
    );
    assert.equal(
      within(region).queryByRole("link", {
        name: messages.fa.outOfStockItems,
      }),
      null,
    );
  });

  it("shows counts with Persian digits on fa", () => {
    renderWithProviders(<AttentionStrip entries={entries} />);

    const items = within(screen.getByRole("list")).getAllByRole("listitem");
    const lowItem = items.find((item) =>
      within(item).queryByRole("link", { name: messages.fa.lowStockItems }),
    );
    const unpaidItem = items.find((item) =>
      within(item).queryByRole("link", { name: messages.fa.unpaidExpenses }),
    );
    assert.ok(lowItem);
    assert.ok(unpaidItem);

    assert.ok(within(lowItem).getByText("۱۲"));
    assert.ok(within(unpaidItem).getByText("۳"));
    assert.equal(/\d/.test(lowItem.textContent ?? ""), false);
    assert.equal(/\d/.test(unpaidItem.textContent ?? ""), false);
  });
});
