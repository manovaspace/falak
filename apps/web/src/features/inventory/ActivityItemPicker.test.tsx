import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { afterEach, describe, it } from "node:test";
import { messages } from "../../lib/i18n";
import { defaultActivityFilter, type Store, type User } from "../../lib/store";
import { opsApi } from "../../shared/api";
import {
  cleanup,
  fireEvent,
  makeTestQueryClient,
  renderWithProviders,
  screen,
  within,
} from "../../test/render";
import { ActivityItemPicker } from "./ActivityItemPicker";
import { ActivityPage } from "./ActivityPage";

const TEST_USER: User = {
  id: "u1",
  name: { fa: "علی رضایی", en: "Ali Rezaei" },
  phone: "",
  role: "admin",
  active: true,
};

const EMPTY_STORE = {
  items: [],
  categories: [],
  locations: [],
  reasons: [],
  users: [TEST_USER],
  balancesVisible: true,
} as unknown as Store;

const SAMPLE_ITEMS = [
  {
    id: "item-1",
    name_fa: "شیر تازه",
    name_en: "Fresh milk",
    category_id: "cat-1",
    unit: "liter" as const,
    storage_condition: "fridge" as const,
    is_active: true,
  },
  {
    id: "item-2",
    name_fa: "پنیر پیتزا",
    name_en: "Pizza cheese",
    category_id: "cat-1",
    unit: "kg" as const,
    storage_condition: "fridge" as const,
    is_active: true,
  },
];

const SAMPLE_CATEGORIES = [
  {
    id: "cat-1",
    name_fa: "لبنیات",
    name_en: "Dairy",
    is_active: true,
  },
];

function walkSourceFiles(dir: string): string[] {
  return fs.readdirSync(dir, { withFileTypes: true }).flatMap((entry) => {
    const full = path.join(dir, entry.name);
    if (entry.isDirectory()) return walkSourceFiles(full);
    return /\.(ts|tsx)$/.test(entry.name) && !/\.test\.tsx?$/.test(entry.name)
      ? [full]
      : [];
  });
}

describe("ActivityItemPicker", () => {
  const originalListItems = opsApi.listItems.bind(opsApi);
  const originalListCategories = opsApi.listCategories.bind(opsApi);
  const originalListLocations = opsApi.listLocations.bind(opsApi);
  const originalListMovements = opsApi.listMovements.bind(opsApi);
  const originalListOperators = opsApi.listMovementOperators.bind(opsApi);

  afterEach(() => {
    cleanup();
    opsApi.listItems = originalListItems;
    opsApi.listCategories = originalListCategories;
    opsApi.listLocations = originalListLocations;
    opsApi.listMovements = originalListMovements;
    opsApi.listMovementOperators = originalListOperators;
  });

  it("opens the picker sheet in-place from the ActivityPage filter sheet", async () => {
    opsApi.listMovements = async () => ({
      items: [],
      total: 0,
      op_total: 0,
      page: 1,
      page_size: 50,
    });
    opsApi.listCategories = async () =>
      ({
        items: SAMPLE_CATEGORIES,
        total: 1,
        page: 1,
        page_size: 100,
      }) as never;
    opsApi.listLocations = async () => ({
      items: [],
      total: 0,
      page: 1,
      page_size: 10,
    });
    opsApi.listMovementOperators = async () => ({
      items: [],
      total: 0,
      page: 1,
      page_size: 10,
    });
    opsApi.listItems = async () =>
      ({
        items: SAMPLE_ITEMS,
        total: 2,
        page: 1,
        page_size: 20,
      }) as never;

    renderWithProviders(
      <ActivityPage
        store={EMPTY_STORE}
        filter={defaultActivityFilter}
        onFilterChange={() => {}}
        dateRange={{ from: "" }}
        onDateRangeChange={() => {}}
        onOpenTransaction={() => {}}
        user={TEST_USER}
      />,
      { queryClient: makeTestQueryClient() },
    );

    fireEvent.click(screen.getByRole("button", { name: messages.fa.filters }));
    const filterDialog = await screen.findByRole("dialog");
    fireEvent.click(
      within(filterDialog).getByRole("button", {
        name: new RegExp(messages.fa.items),
      }),
    );

    const pickerDialog = await screen.findByRole("dialog", {
      name: messages.fa.filterByItem,
    });
    assert.ok(
      await within(pickerDialog).findByRole("button", { name: /شیر تازه/ }),
    );
  });

  it("renders as a bottom multi-select sheet and commits the draft only on confirm", async () => {
    opsApi.listItems = async () =>
      ({
        items: SAMPLE_ITEMS,
        total: 2,
        page: 1,
        page_size: 20,
      }) as never;
    opsApi.listCategories = async () =>
      ({
        items: SAMPLE_CATEGORIES,
        total: 1,
        page: 1,
        page_size: 100,
      }) as never;

    const confirmed: string[][] = [];
    let closed = 0;

    renderWithProviders(
      <ActivityItemPicker
        selectedIds={[]}
        categoryId={undefined}
        onConfirm={(ids) => confirmed.push(ids)}
        onClose={() => {
          closed += 1;
        }}
      />,
      { queryClient: makeTestQueryClient() },
    );

    const dialog = screen.getByRole("dialog", {
      name: messages.fa.filterByItem,
    });
    assert.ok(dialog.classList.contains("bottom-0"));
    assert.equal(dialog.classList.contains("max-md:h-dvh"), false);

    const milkBtn = await within(dialog).findByRole("button", {
      name: /شیر تازه/,
    });
    assert.ok(within(dialog).getAllByText("لبنیات").length >= 1);

    // Tapping a row updates the draft count, without confirming yet.
    fireEvent.click(milkBtn);
    assert.deepEqual(confirmed, []);

    const confirmBtn = within(dialog).getByRole("button", {
      name: `${messages.fa.done} (۱)`,
    });
    fireEvent.click(confirmBtn);
    assert.deepEqual(confirmed, [["item-1"]]);

    // Select all & clear draft controls work before confirm.
    fireEvent.click(
      within(dialog).getByRole("button", { name: messages.fa.selectAll }),
    );
    assert.ok(
      within(dialog).getByRole("button", {
        name: `${messages.fa.done} (۲)`,
      }),
    );
    fireEvent.click(
      within(dialog).getByRole("button", { name: messages.fa.clearSelection }),
    );
    assert.ok(
      within(dialog).getByRole("button", {
        name: `${messages.fa.done} (۰)`,
      }),
    );

    fireEvent.click(
      within(dialog).getByRole("button", { name: messages.fa.close }),
    );
    assert.equal(closed, 1);
    assert.deepEqual(confirmed, [["item-1"]]);
  });

  // No check:arch or check:ui rule forbids links to the retired /inventory/history/items
  // route or checks that its route folder remains deleted; keep that invariant guarded here.
  it("no app code links to /inventory/history/items and the route folder is gone", () => {
    const src = path.resolve(__dirname, "../..");
    const offenders = walkSourceFiles(src).filter((file) =>
      fs.readFileSync(file, "utf-8").includes("/inventory/history/items"),
    );
    assert.deepEqual(
      offenders.map((file) => path.relative(src, file)),
      [],
      "no app code may link to /inventory/history/items (the redirect lives in next.config.ts)",
    );
    assert.equal(
      fs.existsSync(path.join(src, "app/(ops)/inventory/history/items")),
      false,
    );
  });
});
