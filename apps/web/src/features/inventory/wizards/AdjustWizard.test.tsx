import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { OpsApiError } from "@falak/core";
import { LocationSelector } from "../../../components/wizards/WizardComponents";
import { messages } from "../../../lib/i18n";
import type { Store, User } from "../../../lib/store";
import { opsApi } from "../../../shared/api";
import {
  cleanup,
  fireEvent,
  makeTestQueryClient,
  renderWithProviders,
  screen,
  within,
} from "../../../test/render";
import { AdjustWizard } from "./AdjustWizard";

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
  reasons: [],
  users: [TEST_USER],
  balancesVisible: true,
  canManageCatalog: true,
} as unknown as Store;

const SAMPLE_LOCATIONS = [
  {
    id: "loc-1",
    name_fa: "انبار مرکزی",
    name_en: "Central storage",
    storage_condition: "ambient" as const,
    is_active: true,
  },
];

const SAMPLE_ITEMS = [
  {
    id: "item-1",
    name_fa: "شیر تازه",
    name_en: "Fresh milk",
    category_id: "cat-1",
    unit: "liter" as const,
    storage_condition: "fridge" as const,
    current_stock: 5,
    is_active: true,
  },
];

describe("AdjustWizard", () => {
  const originalListLocations = opsApi.listLocations.bind(opsApi);
  const originalGetLocation = opsApi.getLocation.bind(opsApi);
  const originalListItems = opsApi.listItems.bind(opsApi);
  const originalGetItem = opsApi.getItem.bind(opsApi);
  const originalListCategories = opsApi.listCategories.bind(opsApi);
  const originalListBalances = opsApi.listBalances.bind(opsApi);

  afterEach(() => {
    cleanup();
    opsApi.listLocations = originalListLocations;
    opsApi.getLocation = originalGetLocation;
    opsApi.listItems = originalListItems;
    opsApi.getItem = originalGetItem;
    opsApi.listCategories = originalListCategories;
    opsApi.listBalances = originalListBalances;
  });

  function mockServer() {
    const itemQueries: Array<Record<string, unknown>> = [];
    opsApi.listLocations = async () =>
      ({
        items: SAMPLE_LOCATIONS,
        total: 1,
        page: 1,
        page_size: 10,
      }) as never;
    opsApi.getLocation = async (id) =>
      ({ ...SAMPLE_LOCATIONS[0]!, id }) as never;
    opsApi.listItems = async (params) => {
      itemQueries.push((params ?? {}) as Record<string, unknown>);
      return {
        items: SAMPLE_ITEMS,
        total: 1,
        page: 1,
        page_size: 20,
      } as never;
    };
    opsApi.getItem = async (id) => ({ ...SAMPLE_ITEMS[0]!, id }) as never;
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
            current_stock: 5,
            is_low_stock: false,
          },
        ],
        total: 1,
        page: 1,
        page_size: 1,
      }) as never;
    return { itemQueries };
  }

  it("walks through location, stock-first item picker, count submit, and auditNextItem preserving search", async () => {
    const { itemQueries } = mockServer();
    const submitted: Array<{
      requestId: string;
      itemId: string;
      locationId: string;
      actual: number;
    }> = [];

    renderWithProviders(
      <AdjustWizard
        store={TEST_STORE}
        user={TEST_USER}
        onSubmit={async (requestId, itemId, locationId, actual) => {
          submitted.push({ requestId, itemId, locationId, actual });
        }}
        onClose={() => {}}
      />,
      { queryClient: makeTestQueryClient() },
    );

    const dialog = screen.getByRole("dialog", { name: messages.fa.adjust });
    assert.ok(within(dialog).getByText(messages.fa.chooseLocation));

    // Continue stays disabled until a location is chosen, and tap does not auto-advance.
    const continueBtn = within(dialog).getByRole("button", {
      name: messages.fa.continue,
    });
    assert.equal(continueBtn.hasAttribute("disabled"), true);

    const locOption = await within(dialog).findByText("انبار مرکزی");
    fireEvent.click(locOption);
    assert.ok(within(dialog).getByText(messages.fa.chooseLocation));
    assert.equal(continueBtn.hasAttribute("disabled"), false);
    fireEvent.click(continueBtn);

    // Step 2: item step uses stock_location_id and stock_desc sort, shows progress.
    await within(dialog).findByText(messages.fa.chooseItem);
    const itemBtn = await within(dialog).findByRole("button", {
      name: /شیر تازه/,
    });
    assert.ok(
      within(dialog).getByText(
        messages.fa.countProgress
          .replace("{counted}", "۰")
          .replace("{total}", "۱"),
      ),
    );
    assert.ok(
      itemQueries.some(
        (q) =>
          q.stock_location_id === "loc-1" &&
          q.sort === "stock_desc" &&
          q.location_id === undefined,
      ),
    );

    // Type search query before advancing so we can verify auditNextItem keeps it.
    const searchInput = within(dialog).getByPlaceholderText(
      messages.fa.searchItems,
    ) as HTMLInputElement;
    fireEvent.change(searchInput, { target: { value: "شیر" } });

    const step2Continue = within(dialog).getByRole("button", {
      name: messages.fa.continue,
    });
    assert.equal(step2Continue.hasAttribute("disabled"), true);
    fireEvent.click(itemBtn);
    assert.ok(within(dialog).getByText(messages.fa.chooseItem));
    assert.equal(step2Continue.hasAttribute("disabled"), false);
    fireEvent.click(step2Continue);

    // Step 3: actual count with difference and no variance reason.
    await within(dialog).findByRole("heading", {
      name: messages.fa.actualCount,
    });
    assert.equal(within(dialog).queryByText(messages.fa.reason), null);

    const submitBtn = within(dialog).getByRole("button", {
      name: messages.fa.submit,
    });
    assert.equal(submitBtn.hasAttribute("disabled"), true);

    const countInput = within(dialog).getByRole("textbox") as HTMLInputElement;
    // DecimalInput blocks negative sign entry, and empty input keeps Submit disabled.
    fireEvent.change(countInput, { target: { value: "-2" } });
    assert.equal(countInput.value, "۲");
    fireEvent.change(countInput, { target: { value: "" } });
    assert.equal(submitBtn.hasAttribute("disabled"), true);

    fireEvent.change(countInput, { target: { value: "7" } });
    assert.ok(
      await within(dialog).findByText(
        new RegExp(`\\+۲.*${messages.fa.surplus}`),
      ),
    );
    assert.equal(submitBtn.hasAttribute("disabled"), false);

    fireEvent.click(submitBtn);
    await within(dialog).findByText(messages.fa.adjustSuccess);
    assert.equal(submitted.length, 1);
    assert.equal(submitted[0]!.itemId, "item-1");
    assert.equal(submitted[0]!.locationId, "loc-1");
    assert.equal(submitted[0]!.actual, 7);

    // auditNextItem returns to step 1, marks item counted, and preserves search query.
    fireEvent.click(
      within(dialog).getByRole("button", { name: messages.fa.auditNextItem }),
    );
    await within(dialog).findByText(messages.fa.chooseItem);
    assert.ok(within(dialog).getByText(messages.fa.counted));
    assert.ok(
      within(dialog).getByText(
        messages.fa.countProgress
          .replace("{counted}", "۱")
          .replace("{total}", "۱"),
      ),
    );
    assert.equal(
      (
        within(dialog).getByPlaceholderText(
          messages.fa.searchItems,
        ) as HTMLInputElement
      ).value,
      "شیر",
    );
  });

  it("hides stock filter when balancesVisible is false and maps server errors through applyServerErrors", async () => {
    mockServer();

    renderWithProviders(
      <AdjustWizard
        store={{ ...TEST_STORE, balancesVisible: false }}
        user={TEST_USER}
        onSubmit={async () => {
          throw new OpsApiError(
            "suspended",
            403,
            undefined,
            "subscription_suspended",
          );
        }}
        onClose={() => {}}
      />,
      { queryClient: makeTestQueryClient() },
    );

    const dialog = screen.getByRole("dialog", { name: messages.fa.adjust });
    fireEvent.click(await within(dialog).findByText("انبار مرکزی"));
    fireEvent.click(
      within(dialog).getByRole("button", { name: messages.fa.continue }),
    );

    await within(dialog).findByRole("button", { name: /شیر تازه/ });
    // Only 1 sort ("nameAsc") so sort button is omitted; stock filter is absent.
    assert.equal(
      within(dialog).queryByRole("button", { name: messages.fa.sortBy }),
      null,
    );
    fireEvent.click(
      within(dialog).getByRole("button", { name: messages.fa.filters }),
    );
    const filterSheet = await screen.findAllByRole("dialog");
    assert.equal(
      within(filterSheet[filterSheet.length - 1]!).queryByText(
        messages.fa.stockBalance,
      ),
      null,
    );
    fireEvent.click(
      within(filterSheet[filterSheet.length - 1]!).getByRole("button", {
        name: messages.fa.close,
      }),
    );

    fireEvent.click(within(dialog).getByRole("button", { name: /شیر تازه/ }));
    fireEvent.click(
      within(dialog).getByRole("button", { name: messages.fa.continue }),
    );
    fireEvent.change(within(dialog).getByRole("textbox"), {
      target: { value: "3" },
    });
    fireEvent.click(
      within(dialog).getByRole("button", { name: messages.fa.submit }),
    );

    assert.ok(
      await within(dialog).findByText(messages.fa.subscriptionSuspendedError),
    );
    assert.ok(within(dialog).getByRole("button", { name: messages.fa.retry }));
  });

  it("LocationSelector searches and pages locations on the server", async () => {
    const queries: Array<{ q?: string; page?: number }> = [];
    opsApi.listLocations = async (params) => {
      queries.push({ q: params?.q, page: params?.page });
      return {
        items: SAMPLE_LOCATIONS,
        total: 15,
        page: params?.page ?? 1,
        page_size: 10,
      } as never;
    };

    renderWithProviders(<LocationSelector value="" onChange={() => {}} />, {
      queryClient: makeTestQueryClient(),
    });

    await screen.findByText("انبار مرکزی");
    const searchBox = screen.getByPlaceholderText(messages.fa.searchLocations);
    fireEvent.change(searchBox, { target: { value: "انبار" } });
    await new Promise((resolve) => setTimeout(resolve, 20));
    assert.ok(queries.some((q) => q.q === "انبار" && q.page === 1));

    const nextBtn = screen.getByRole("button", {
      name: messages.fa.paginationNext,
    });
    fireEvent.click(nextBtn);
    await new Promise((resolve) => setTimeout(resolve, 20));
    assert.ok(queries.some((q) => q.page === 2));
  });
});
