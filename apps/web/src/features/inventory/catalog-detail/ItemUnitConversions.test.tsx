import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { messages } from "../../../lib/i18n";
import type { Item } from "../../../lib/store";
import { opsApi } from "../../../shared/api";
import {
  cleanup,
  fireEvent,
  makeTestQueryClient,
  renderWithProviders,
  resetTestSession,
  screen,
  seedTestSession,
} from "../../../test/render";
import { ItemUnitConversions } from "./ItemUnitConversions";

const SAMPLE_ITEM: Item = {
  id: "item-1",
  name: { fa: "مرغ", en: "Chicken" },
  categoryId: "cat-1",
  unit: "kg",
  condition: "fridge",
  glyph: "CK",
  color: "gold",
  minStock: 10,
  stock: 25,
  active: true,
};

afterEach(() => {
  cleanup();
  resetTestSession();
});

describe("ItemUnitConversions", () => {
  it("hides add/delete actions without inventory.catalog.manage and renders conversions for readers", async () => {
    seedTestSession(["inventory.catalog.read", "parties.read"]);
    opsApi.listUnitConversions = async () => ({
      items: [
        {
          id: "conv-1",
          org_id: "org-1",
          supplier_party_id: "sup-1",
          item_id: "item-1",
          supplier_unit: "کارتن",
          stock_unit: "kg",
          factor: "12",
          created_at: "2026-12-10T00:00:00Z",
          updated_at: "2026-12-10T00:00:00Z",
        },
      ],
    });
    opsApi.listParties = async () => ({
      items: [
        {
          id: "sup-1",
          kind: "organization",
          display_name: "تأمین‌کننده الف",
          is_active: true,
          version: 1,
          roles: [],
          created_at: "2026-12-10T00:00:00Z",
          updated_at: "2026-12-10T00:00:00Z",
        },
      ],
      total: 1,
      page: 1,
      page_size: 50,
    });

    renderWithProviders(<ItemUnitConversions item={SAMPLE_ITEM} />, {
      queryClient: makeTestQueryClient(),
    });

    assert.ok(await screen.findByText("۱ کارتن = ۱۲ کیلوگرم"));
    assert.equal(
      screen.queryByRole("button", { name: messages.fa.unitConversionAdd }),
      null,
    );
    assert.equal(
      screen.queryByRole("button", { name: messages.fa.unitConversionDelete }),
      null,
    );
  });

  it("shows add button and opens sheet for inventory.catalog.manage", async () => {
    seedTestSession([
      "inventory.catalog.read",
      "inventory.catalog.manage",
      "parties.read",
    ]);
    opsApi.listUnitConversions = async () => ({ items: [] });
    opsApi.listParties = async () => ({
      items: [],
      total: 0,
      page: 1,
      page_size: 50,
    });

    renderWithProviders(<ItemUnitConversions item={SAMPLE_ITEM} />, {
      queryClient: makeTestQueryClient(),
    });

    const addBtn = await screen.findByRole("button", {
      name: messages.fa.unitConversionAdd,
    });
    fireEvent.click(addBtn);
    assert.ok(screen.getByRole("dialog"));
    assert.ok(
      screen.getByPlaceholderText(
        messages.fa.unitConversionSupplierUnitPlaceholder,
      ),
    );
  });
});
