import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { DialogProvider } from "../../components/Dialog";
import { messages } from "../../lib/i18n";
import type { CatalogActions, CatalogEntry } from "../../lib/store";
import { opsApi } from "../../shared/api";
import {
  cleanup,
  fireEvent,
  makeTestQueryClient,
  renderWithProviders,
  screen,
  within,
} from "../../test/render";
import { AddItemDialog } from "./AddItemDialog";

describe("AddItemDialog", () => {
  const originalListCategories = opsApi.listCategories.bind(opsApi);

  afterEach(() => {
    cleanup();
    opsApi.listCategories = originalListCategories;
  });

  it("loads categories from the server without a store prop and saves a new item", async () => {
    let categoryFetches = 0;
    opsApi.listCategories = async () => {
      categoryFetches += 1;
      return {
        items: [
          {
            id: "cat-server-1",
            name_fa: "لبنیات",
            name_en: "Dairy",
            is_active: true,
          },
        ],
        total: 1,
        page: 1,
        page_size: 100,
      } as never;
    };

    const saved: Array<{ entry: CatalogEntry; creating: boolean }> = [];
    let closed = 0;
    const catalog: CatalogActions = {
      save: async (entry, creating) => {
        saved.push({ entry, creating });
      },
      setActive: async () => {},
    };

    renderWithProviders(
      <DialogProvider>
        <AddItemDialog
          catalog={catalog}
          onClose={() => {
            closed += 1;
          }}
        />
      </DialogProvider>,
      { queryClient: makeTestQueryClient() },
    );

    const dialog = screen.getByRole("dialog", { name: messages.fa.addItem });
    const categoryTrigger = await within(dialog).findByRole("combobox", {
      name: messages.fa.category,
    });
    // Wait for server category to populate and enable the trigger.
    await within(categoryTrigger).findByText("لبنیات");
    assert.equal(categoryTrigger.hasAttribute("disabled"), false);
    assert.equal(categoryFetches, 1);

    const nameInput = within(dialog).getByRole("textbox", {
      name: new RegExp(messages.fa.nameFa),
    });
    fireEvent.change(nameInput, { target: { value: "شیر تازه" } });
    fireEvent.click(
      within(dialog).getByRole("button", { name: messages.fa.save }),
    );

    await new Promise((resolve) => setTimeout(resolve, 20));
    assert.equal(saved.length, 1);
    assert.equal(saved[0]!.creating, true);
    assert.equal(saved[0]!.entry.kind, "items");
    if (saved[0]!.entry.kind === "items") {
      assert.equal(saved[0]!.entry.value.name.fa, "شیر تازه");
      assert.equal(saved[0]!.entry.value.categoryId, "cat-server-1");
    }
    assert.equal(closed, 1);
  });

  it("shows an error dialog and stays open when saving fails", async () => {
    opsApi.listCategories = async () =>
      ({
        items: [
          {
            id: "cat-1",
            name_fa: "لبنیات",
            name_en: "Dairy",
            is_active: true,
          },
        ],
        total: 1,
        page: 1,
        page_size: 100,
      }) as never;

    let closed = 0;
    const catalog: CatalogActions = {
      save: async () => {
        throw new Error("save failed");
      },
      setActive: async () => {},
    };

    renderWithProviders(
      <DialogProvider>
        <AddItemDialog
          catalog={catalog}
          onClose={() => {
            closed += 1;
          }}
        />
      </DialogProvider>,
      { queryClient: makeTestQueryClient() },
    );

    const categoryTrigger = screen.getByRole("combobox", {
      name: messages.fa.category,
    });
    await within(categoryTrigger).findByText("لبنیات");
    fireEvent.change(
      screen.getByRole("textbox", { name: new RegExp(messages.fa.nameFa) }),
      { target: { value: "پنیر" } },
    );
    fireEvent.click(screen.getByRole("button", { name: messages.fa.save }));

    const alertDialog = await screen.findByRole("alertdialog");
    assert.ok(within(alertDialog).getByText(messages.fa.actionFailedTitle));
    assert.equal(closed, 0);
  });
});
