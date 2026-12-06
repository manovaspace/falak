import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { messages } from "../../lib/i18n";
import type { CatalogEntry } from "../../lib/store";
import { opsApi } from "../../shared/api";
import {
  cleanup,
  fireEvent,
  makeTestQueryClient,
  renderWithProviders,
  screen,
  within,
} from "../../test/render";
import CatalogEntryDialog from "./CatalogEntryDialog";

describe("CatalogEntryDialog", () => {
  const originalListCategories = opsApi.listCategories.bind(opsApi);

  afterEach(() => {
    cleanup();
    opsApi.listCategories = originalListCategories;
  });

  it("renders inside a full ResponsiveSheet with modal dialog semantics and closes on Cancel or Escape", () => {
    opsApi.listCategories = async () => ({
      items: [],
      total: 0,
      page: 1,
      page_size: 100,
    });

    let closed = 0;
    renderWithProviders(
      <CatalogEntryDialog
        kind="locations"
        onSave={() => {}}
        onClose={() => {
          closed += 1;
        }}
      />,
      { queryClient: makeTestQueryClient() },
    );

    const dialog = screen.getByRole("dialog", {
      name: messages.fa.addLocation,
    });
    assert.equal(dialog.getAttribute("aria-modal"), "true");
    assert.ok(dialog.classList.contains("max-md:h-dvh"));

    const saveButton = within(dialog).getByRole("button", {
      name: messages.fa.save,
    });
    assert.equal(saveButton.getAttribute("form"), "catalog-entry-form");

    fireEvent.click(
      within(dialog).getByRole("button", { name: messages.fa.cancel }),
    );
    assert.equal(closed, 1);
    fireEvent.keyDown(document, { key: "Escape" });
    assert.ok(closed >= 2);
  });

  it("loads categories only for items and defaults to the first loaded category on submit", async () => {
    let categoryCalls = 0;
    opsApi.listCategories = async () => {
      categoryCalls += 1;
      return {
        items: [
          {
            id: "cat-first",
            name_fa: "لبنیات",
            name_en: "Dairy",
            is_active: true,
          },
          {
            id: "cat-second",
            name_fa: "نوشیدنی",
            name_en: "Beverages",
            is_active: true,
          },
        ],
        total: 2,
        page: 1,
        page_size: 100,
      } as never;
    };

    renderWithProviders(
      <CatalogEntryDialog
        kind="locations"
        onSave={() => {}}
        onClose={() => {}}
      />,
      { queryClient: makeTestQueryClient() },
    );
    assert.equal(categoryCalls, 0);
    cleanup();

    const saved: CatalogEntry[] = [];
    renderWithProviders(
      <CatalogEntryDialog
        kind="items"
        onSave={(entry) => {
          saved.push(entry);
        }}
        onClose={() => {}}
      />,
      { queryClient: makeTestQueryClient() },
    );

    const dialog = screen.getByRole("dialog", { name: messages.fa.addItem });
    const categoryTrigger = within(dialog).getByRole("combobox", {
      name: messages.fa.category,
    });
    await within(categoryTrigger).findByText("لبنیات");
    assert.equal(categoryCalls, 1);

    fireEvent.change(
      within(dialog).getByRole("textbox", {
        name: new RegExp(messages.fa.nameFa),
      }),
      { target: { value: "ماست" } },
    );
    fireEvent.click(
      within(dialog).getByRole("button", { name: messages.fa.save }),
    );

    await new Promise((resolve) => setTimeout(resolve, 20));
    assert.equal(saved.length, 1);
    assert.equal(saved[0]!.kind, "items");
    if (saved[0]!.kind === "items") {
      assert.equal(saved[0]!.value.categoryId, "cat-first");
      assert.equal(saved[0]!.value.name.fa, "ماست");
    }
  });
});
