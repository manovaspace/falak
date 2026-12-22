import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { RowList } from "@manovaspace/ui";
import type { Item, NamedEntity } from "../../lib/store";
import {
  cleanup,
  renderWithProviders,
  screen,
  within,
} from "../../test/render";
import { ItemMovementRow } from "./ItemMovementRow";

describe("ItemMovementRow", () => {
  afterEach(() => cleanup());

  it("links recent movement rows with an id and keeps id-less rows static", () => {
    const item = {
      id: "item-1",
      name: { fa: "شیر", en: "Milk" },
      categoryId: "cat-1",
      unit: "liter",
      condition: "fridge",
      glyph: "milk",
      color: "sage",
      active: true,
    } as Item;
    const loc = {
      id: "loc-1",
      name: { fa: "یخچال", en: "Fridge" },
      active: true,
    } as NamedEntity;

    renderWithProviders(
      <RowList variant="inset">
        <ItemMovementRow
          item={item}
          locationOf={(id) => (id === "loc-1" ? loc : undefined)}
          movement={{
            transaction: {
              id: "tx-1",
              type: "receive",
              userId: "u1",
              createdAt: "2026-11-01T10:00:00Z",
              lines: [],
            },
            line: { itemId: "item-1", quantity: 3, to: "loc-1" },
          }}
        />
        <ItemMovementRow
          item={item}
          locationOf={() => undefined}
          movement={{
            transaction: {
              id: "",
              type: "consume",
              userId: "u1",
              createdAt: "2026-11-01T11:00:00Z",
              lines: [],
            },
            line: { itemId: "item-1", quantity: 1, from: "loc-1" },
          }}
        />
      </RowList>,
    );

    const rows = screen.getAllByRole("listitem");
    assert.equal(rows.length, 2);
    const link = within(rows[0]!).getByRole("link");
    assert.equal(link.getAttribute("href"), "/inventory/history/tx-1");
    assert.equal(rows[0]!.querySelector('[data-slot="row-chevron"]'), null);
    assert.equal(within(rows[1]!).queryByRole("link"), null);
    assert.equal(rows[1]!.querySelector('[data-slot="row-chevron"]'), null);
  });
});
