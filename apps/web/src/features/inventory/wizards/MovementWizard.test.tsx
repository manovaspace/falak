import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { OpsApiError } from "@falak/core";
import { DialogProvider } from "../../../components/Dialog";
import { messages } from "../../../lib/i18n";
import { operationTitles } from "../../../lib/operations";
import type { InventoryTransaction, Store, User } from "../../../lib/store";
import { opsApi } from "../../../shared/api";
import {
  cleanup,
  fireEvent,
  makeTestQueryClient,
  renderWithProviders,
  screen,
  within,
} from "../../../test/render";
import { MovementWizard } from "./MovementWizard";

const TEST_USER: User = {
  id: "u1",
  name: { fa: "مدیر", en: "Admin" },
  phone: "",
  role: "admin",
  active: true,
};

const TEST_STORE = {
  items: [],
  categories: [],
  locations: [],
  reasons: [
    {
      id: "reason-expired",
      name: { fa: "تاریخ گذشته", en: "Expired" },
      type: "waste",
      active: true,
    },
    {
      id: "reason-other",
      name: { fa: "سایر", en: "Other" },
      type: "waste",
      isOther: true,
      active: true,
    },
  ],
  users: [TEST_USER],
  balancesVisible: true,
  canManageCatalog: true,
} as unknown as Store;

const LOCATIONS = [
  {
    id: "loc-1",
    name_fa: "یخچال اصلی",
    name_en: "Main fridge",
    storage_condition: "fridge" as const,
    is_active: true,
  },
  {
    id: "loc-2",
    name_fa: "انبار خشک",
    name_en: "Dry storage",
    storage_condition: "ambient" as const,
    is_active: true,
  },
  {
    id: "loc-3",
    name_fa: "فریزر",
    name_en: "Freezer",
    storage_condition: "icebox" as const,
    is_active: true,
  },
];

const ITEMS = [
  {
    id: "item-1",
    name_fa: "شیر تازه",
    name_en: "Fresh milk",
    category_id: "cat-1",
    unit: "liter" as const,
    storage_condition: "fridge" as const,
    current_stock: 10,
    is_active: true,
  },
  {
    id: "item-2",
    name_fa: "پنیر پیتزا",
    name_en: "Pizza cheese",
    category_id: "cat-1",
    unit: "kg" as const,
    storage_condition: "fridge" as const,
    current_stock: 8,
    is_active: true,
  },
];

describe("MovementWizard", () => {
  const originalListLocations = opsApi.listLocations.bind(opsApi);
  const originalListItems = opsApi.listItems.bind(opsApi);
  const originalListCategories = opsApi.listCategories.bind(opsApi);
  const originalListBalances = opsApi.listBalances.bind(opsApi);

  afterEach(() => {
    cleanup();
    opsApi.listLocations = originalListLocations;
    opsApi.listItems = originalListItems;
    opsApi.listCategories = originalListCategories;
    opsApi.listBalances = originalListBalances;
  });

  function mockServer() {
    opsApi.listLocations = async () =>
      ({
        items: LOCATIONS,
        total: LOCATIONS.length,
        page: 1,
        page_size: 20,
      }) as never;
    opsApi.listItems = async () =>
      ({
        items: ITEMS,
        total: ITEMS.length,
        page: 1,
        page_size: 20,
      }) as never;
    opsApi.listCategories = async () =>
      ({
        items: [
          { id: "cat-1", name_fa: "لبنیات", name_en: "Dairy", is_active: true },
        ],
        total: 1,
        page: 1,
        page_size: 100,
      }) as never;
    opsApi.listBalances = async () =>
      ({
        items: [
          {
            item_id: "item-1",
            location_id: "loc-1",
            current_stock: 10,
            is_low_stock: false,
          },
          {
            item_id: "item-2",
            location_id: "loc-1",
            current_stock: 8,
            is_low_stock: false,
          },
        ],
        total: 2,
        page: 1,
        page_size: 100,
      }) as never;
  }

  it("requires explicit Continue on source and items, pages multi-item details, keeps drafts on back, and offers changeDestination on storage mismatch", async () => {
    mockServer();
    let failWithMismatch = true;
    const submitted: InventoryTransaction[] = [];

    renderWithProviders(
      <DialogProvider>
        <MovementWizard
          type="transfer"
          store={TEST_STORE}
          user={TEST_USER}
          onSubmit={async (tx) => {
            if (failWithMismatch) {
              throw new OpsApiError(
                "mismatch",
                409,
                undefined,
                "storage_mismatch",
              );
            }
            submitted.push(tx);
          }}
          onClose={() => {}}
        />
      </DialogProvider>,
      { queryClient: makeTestQueryClient() },
    );

    const dialog = screen.getByRole("dialog", {
      name: messages.fa[operationTitles.transfer],
    });
    assert.ok(within(dialog).getByText(messages.fa.chooseSource));

    // Choosing source does not auto-advance; Continue is required.
    const continueBtn = within(dialog).getByRole("button", {
      name: messages.fa.continue,
    });
    assert.equal(continueBtn.hasAttribute("disabled"), true);
    fireEvent.click(await within(dialog).findByText("یخچال اصلی"));
    assert.ok(within(dialog).getByText(messages.fa.chooseSource));
    assert.equal(continueBtn.hasAttribute("disabled"), false);
    fireEvent.click(continueBtn);

    // ItemsStep: tapping an item does not auto-advance; clearSelection clears selection.
    await within(dialog).findByText(messages.fa.chooseItems);
    const milkBtn = await within(dialog).findByRole("button", {
      name: /شیر تازه/,
    });
    const cheeseBtn = within(dialog).getByRole("button", {
      name: /پنیر پیتزا/,
    });
    fireEvent.click(milkBtn);
    assert.ok(within(dialog).getByText(messages.fa.chooseItems));
    fireEvent.click(
      within(dialog).getByRole("button", { name: messages.fa.clearSelection }),
    );
    assert.ok(within(dialog).getByText(messages.fa.noItemsSelected));

    // Select two items and advance to details (split per item page).
    fireEvent.click(milkBtn);
    fireEvent.click(cheeseBtn);
    fireEvent.click(
      within(dialog).getByRole("button", { name: messages.fa.continue }),
    );

    // Item 1 of 2: transfer cannot split allocations.
    await within(dialog).findByText(/۱ \/ ۲/);
    assert.equal(
      within(dialog).queryByRole("button", { name: messages.fa.addAllocation }),
      null,
    );
    const qty1 = within(dialog).getByRole("textbox");
    fireEvent.change(qty1, { target: { value: "3" } });

    // Open destination combobox: source ("یخچال اصلی") is excluded.
    fireEvent.click(within(dialog).getByRole("combobox"));
    assert.equal(screen.queryByRole("button", { name: "یخچال اصلی" }), null);
    fireEvent.click(await screen.findByRole("button", { name: "انبار خشک" }));

    // Next item button advances to item 2 of 2.
    fireEvent.click(
      within(dialog).getByRole("button", { name: messages.fa.nextItem }),
    );
    await within(dialog).findByText(/۲ \/ ۲/);

    // Going back keeps drafts.
    fireEvent.click(
      within(dialog).getByRole("button", { name: messages.fa.back }),
    );
    await within(dialog).findByText(/۱ \/ ۲/);
    assert.equal(
      (within(dialog).getByRole("textbox") as HTMLInputElement).value,
      "۳",
    );

    // Fill item 2 and advance to review.
    fireEvent.click(
      within(dialog).getByRole("button", { name: messages.fa.nextItem }),
    );
    await within(dialog).findByText(/۲ \/ ۲/);
    fireEvent.change(within(dialog).getByRole("textbox"), {
      target: { value: "2" },
    });
    fireEvent.click(within(dialog).getByRole("combobox"));
    fireEvent.click(await screen.findByRole("button", { name: "انبار خشک" }));

    fireEvent.click(
      within(dialog).getByRole("button", { name: messages.fa.continue }),
    );
    await within(dialog).findByRole("button", { name: messages.fa.submit });

    // Storage mismatch maps through applyServerErrors and offers changeDestination.
    fireEvent.click(
      within(dialog).getByRole("button", { name: messages.fa.submit }),
    );
    assert.ok(await within(dialog).findByText(messages.fa.storageMismatch));
    assert.ok(
      within(dialog).getByRole("button", {
        name: messages.fa.changeDestination,
      }),
    );

    failWithMismatch = false;
    fireEvent.click(
      within(dialog).getByRole("button", { name: messages.fa.retry }),
    );
    assert.ok(await within(dialog).findByText(messages.fa.transferSuccess));
    assert.equal(submitted.length, 1);
    assert.equal(submitted[0]!.lines.length, 2);
  });

  it("allows receive to split an item across destinations and excludes taken destinations", async () => {
    mockServer();

    renderWithProviders(
      <DialogProvider>
        <MovementWizard
          type="receive"
          store={TEST_STORE}
          user={TEST_USER}
          onSubmit={async () => {}}
          onClose={() => {}}
        />
      </DialogProvider>,
      { queryClient: makeTestQueryClient() },
    );

    const dialog = screen.getByRole("dialog", {
      name: messages.fa[operationTitles.receive],
    });
    // Receive starts on items step directly.
    fireEvent.click(
      await within(dialog).findByRole("button", { name: /شیر تازه/ }),
    );
    fireEvent.click(
      within(dialog).getByRole("button", { name: messages.fa.continue }),
    );

    await within(dialog).findByText(/۱ \/ ۱/);
    const addAllocBtn = await within(dialog).findByRole("button", {
      name: messages.fa.addAllocation,
    });
    fireEvent.click(addAllocBtn);

    const comboboxes = within(dialog).getAllByRole("combobox");
    assert.equal(comboboxes.length, 2);

    // Pick a destination on row 1; row 2 starts with the first open location ("یخچال اصلی"),
    // so row 1 excludes "یخچال اصلی" and picking "انبار خشک" on row 1 excludes it from row 2.
    fireEvent.click(comboboxes[0]!);
    assert.equal(screen.queryByRole("button", { name: "یخچال اصلی" }), null);
    fireEvent.click(await screen.findByRole("button", { name: "انبار خشک" }));

    fireEvent.click(comboboxes[1]!);
    assert.equal(screen.queryByRole("button", { name: "انبار خشک" }), null);
    assert.ok(await screen.findByRole("button", { name: "یخچال اصلی" }));
  });

  it("renders Combobox waste reasons and shows otherDescription only for isOther reasons", async () => {
    mockServer();

    renderWithProviders(
      <DialogProvider>
        <MovementWizard
          type="waste"
          store={TEST_STORE}
          user={TEST_USER}
          onSubmit={async () => {}}
          onClose={() => {}}
        />
      </DialogProvider>,
      { queryClient: makeTestQueryClient() },
    );

    const dialog = screen.getByRole("dialog", {
      name: messages.fa[operationTitles.waste],
    });
    fireEvent.click(await within(dialog).findByText("یخچال اصلی"));
    fireEvent.click(
      within(dialog).getByRole("button", { name: messages.fa.continue }),
    );
    fireEvent.click(
      await within(dialog).findByRole("button", { name: /شیر تازه/ }),
    );
    fireEvent.click(
      within(dialog).getByRole("button", { name: messages.fa.continue }),
    );

    await within(dialog).findByText(messages.fa.setUsage);
    assert.equal(
      within(dialog).queryByRole("textbox", {
        name: messages.fa.otherDescription,
      }),
      null,
    );

    const reasonCombo = within(dialog).getByRole("combobox");
    fireEvent.click(reasonCombo);
    fireEvent.click(await screen.findByRole("option", { name: "سایر" }));

    assert.ok(
      await within(dialog).findByRole("textbox", {
        name: messages.fa.otherDescription,
      }),
    );
  });
});
