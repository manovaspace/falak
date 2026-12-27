import assert from "node:assert/strict";
import { afterEach, beforeEach, describe, it } from "node:test";
import { SearchParamsContext } from "next/dist/shared/lib/hooks-client-context.shared-runtime";
import FinanceCategoriesRoute from "../../../app/(ops)/finance/categories/page";
import { messages } from "../../../lib/i18n";
import financeManifest from "../../../modules/finance/manifest";
import { opsApi } from "../../../shared/api";
import {
  cleanup,
  fireEvent,
  makeTestQueryClient,
  renderWithRouter,
  resetTestSession,
  screen,
  seedTestSession,
  within,
} from "../../../test/render";
import { transactionCategoryKeys } from "../api/keys";
import {
  CATEGORY_NATURES,
  type TransactionCategory,
} from "../model/categories";
import { CATEGORY_NATURE_LABEL_KEYS } from "./category-helpers";
import TransactionCategoriesPage from "./TransactionCategoriesPage";

const SAMPLE_CATEGORIES: TransactionCategory[] = [
  {
    id: "cat-1",
    parent_id: null,
    depth: 1,
    nature: "cost_of_sales",
    nature_locked: false,
    slug: "ingredients",
    name_fa: "مواد اولیه",
    name_en: "Ingredients",
    standard_category_code: "ingredients",
    field_toggles: {
      counterparty: "optional",
      person: "optional",
      site: "optional",
      item_lines: "optional",
      attachment: "optional",
      period: "optional",
    },
    sort_order: 1,
    is_active: true,
  },
  {
    id: "cat-2",
    parent_id: "cat-1",
    depth: 2,
    nature: "operating",
    nature_locked: false,
    slug: "packaging",
    name_fa: "بسته‌بندی",
    name_en: "Packaging",
    standard_category_code: null,
    field_toggles: {
      counterparty: "optional",
      person: "hidden",
      site: "optional",
      item_lines: "optional",
      attachment: "optional",
      period: "optional",
    },
    sort_order: 2,
    is_active: false,
  },
];

describe("TransactionCategoriesPage, i18n and manifest", () => {
  const origListCats = opsApi.listTransactionCategories.bind(opsApi);
  const origListTransactions = opsApi.listTransactions.bind(opsApi);
  const origAnimate = Element.prototype.animate;

  beforeEach(() => {
    cleanup();
    resetTestSession();
  });

  afterEach(() => {
    cleanup();
    resetTestSession();
    opsApi.listTransactionCategories = origListCats;
    opsApi.listTransactions = origListTransactions;
    Element.prototype.animate = origAnimate;
  });

  function seedCategories(canManage: boolean) {
    const queryClient = makeTestQueryClient();
    queryClient.setQueryData(
      canManage ? transactionCategoryKeys.admin : transactionCategoryKeys.all,
      SAMPLE_CATEGORIES,
    );
    queryClient.setQueryData(transactionCategoryKeys.all, SAMPLE_CATEGORIES);
    opsApi.listTransactionCategories = async () => SAMPLE_CATEGORIES;
    opsApi.listTransactions = async () => ({
      items: [],
      page: 1,
      page_size: 20,
      total: 0,
    });
    return queryClient;
  }

  it("renders AppListPage, RowList, badges, detail sheet and gates addAction on finance.categories.manage", () => {
    seedTestSession(["finance.categories.manage", "finance.entries.read"]);
    renderWithRouter(
      <SearchParamsContext.Provider value={new URLSearchParams()}>
        <TransactionCategoriesPage />
      </SearchParamsContext.Provider>,
      { queryClient: seedCategories(true), pathname: "/finance/categories" },
    );

    assert.equal(screen.queryByRole("table"), null);
    assert.equal(
      screen.getAllByRole("button", {
        name: messages.fa.addTransactionCategory,
      }).length,
      2,
    );

    const list = screen.getByRole("list");
    assert.equal(list.getAttribute("data-variant"), "flush");
    const rows = within(list).getAllByRole("listitem");
    assert.equal(rows.length, 2);

    // Rows show only the current-locale name (with parent path when nested) and pin status at the row end.
    assert.equal(within(rows[0]!).queryByText(/Ingredients/), null);
    assert.equal(within(rows[1]!).queryByText(/Packaging/), null);
    assert.ok(within(rows[1]!).getByText("مواد اولیه"));
    const firstRowLayout = within(rows[0]!).getByRole("button", {
      name: /مواد اولیه/,
    }).firstElementChild as HTMLElement;
    assert.ok(firstRowLayout.classList.contains("justify-between"));
    assert.equal(
      firstRowLayout.lastElementChild?.textContent?.trim(),
      messages.fa.active,
    );

    fireEvent.click(
      within(rows[0]!).getByRole("button", { name: /مواد اولیه/ }),
    );
    const dialog = screen.getByRole("dialog");
    assert.ok(within(dialog).getByText(messages.fa.transactionsInCategory));

    cleanup();
    resetTestSession();

    seedTestSession(["finance.entries.read"]);
    renderWithRouter(
      <SearchParamsContext.Provider value={new URLSearchParams()}>
        <TransactionCategoriesPage />
      </SearchParamsContext.Provider>,
      { queryClient: seedCategories(false), pathname: "/finance/categories" },
    );
    assert.equal(
      screen.queryByRole("button", {
        name: messages.fa.addTransactionCategory,
      }),
      null,
    );
  });

  it("filters by status and all 10 natures with count placeholder and shows skeleton after delay", async () => {
    Element.prototype.animate =
      undefined as unknown as typeof Element.prototype.animate;
    seedTestSession(["finance.categories.manage"]);
    const pendingClient = makeTestQueryClient();
    opsApi.listTransactionCategories = () => new Promise(() => {});

    renderWithRouter(
      <SearchParamsContext.Provider value={new URLSearchParams()}>
        <TransactionCategoriesPage />
      </SearchParamsContext.Provider>,
      { queryClient: pendingClient, pathname: "/finance/categories" },
    );
    assert.equal(screen.queryByRole("status"), null);
    assert.ok(await screen.findByRole("status"));

    cleanup();
    resetTestSession();

    seedTestSession(["finance.categories.manage"]);
    renderWithRouter(
      <SearchParamsContext.Provider value={new URLSearchParams()}>
        <TransactionCategoriesPage />
      </SearchParamsContext.Provider>,
      { queryClient: seedCategories(true), pathname: "/finance/categories" },
    );

    assert.ok(
      screen.getByRole("textbox", {
        name: messages.fa.searchCategoriesCount.replace("{n}", "۲"),
      }),
    );

    fireEvent.click(screen.getByRole("button", { name: messages.fa.filters }));
    const dialog = screen.getByRole("dialog");
    fireEvent.click(
      within(dialog).getByRole("button", { name: messages.fa.categoryNature }),
    );
    for (const nature of CATEGORY_NATURES) {
      assert.ok(
        within(dialog).getByText(
          messages.fa[CATEGORY_NATURE_LABEL_KEYS[nature]],
        ),
      );
    }

    fireEvent.click(
      within(dialog).getByRole("button", { name: messages.fa.back }),
    );
    fireEvent.click(
      within(dialog).getByRole("button", { name: messages.fa.status }),
    );
    fireEvent.click(within(dialog).getByText(messages.fa.inactive));
    fireEvent.click(
      within(dialog).getByRole("button", {
        name: new RegExp(messages.fa.showResultsCount.replace("{count}", "۱")),
      }),
    );

    const rowList = document.querySelector(
      'ul[data-slot="row-list"]',
    ) as HTMLElement | null;
    assert.ok(rowList);
    assert.equal(within(rowList).getAllByRole("listitem").length, 1);
    assert.ok(within(rowList).getByText("بسته‌بندی"));

    fireEvent.click(
      screen.getByRole("button", {
        name: `${messages.fa.clearFilter}: ${messages.fa.inactive}`,
      }),
    );
    assert.equal(within(rowList).getAllByRole("listitem").length, 2);
  });

  it("renders FinanceCategoriesRoute", () => {
    seedTestSession(["finance.categories.manage"]);
    renderWithRouter(
      <SearchParamsContext.Provider value={new URLSearchParams()}>
        <FinanceCategoriesRoute />
      </SearchParamsContext.Provider>,
      { queryClient: seedCategories(true) },
    );
    assert.ok(screen.getByRole("list"));
  });

  it("i18n has nature, toggle, standard category, and error copy in both fa and en", () => {
    assert.equal("transactionCategoriesEmpty" in messages.en, false);
    for (const key of [
      "searchCategoriesCount",
      "categoryNature",
      "categoryNatureSales",
      "categoryNatureCostOfSales",
      "categoryNatureStaff",
      "categoryNatureOperating",
      "categoryNatureOtherIncome",
      "categoryNatureTax",
      "categoryNatureAssets",
      "categoryNatureOwner",
      "categoryNatureFinancing",
      "categoryNatureHeldForOthers",
      "categoryFieldToggles",
      "categoryToggleCounterparty",
      "categoryTogglePerson",
      "categoryToggleSite",
      "categoryToggleItemLines",
      "categoryToggleAttachment",
      "categoryTogglePeriod",
      "toggleRequired",
      "toggleOptional",
      "toggleHidden",
      "categoryParent",
      "categoryStandardCode",
      "categoryNatureLockedError",
    ]) {
      assert.ok(
        key in messages.fa && key in messages.en,
        `${key} must exist in both fa and en maps`,
      );
    }
  });

  it("Finance manifest contains categories admin section", () => {
    const section = financeManifest.sections.find(
      (s) => s.key === "categories",
    );
    assert.equal(section?.path, "/finance/categories");
    assert.equal(section?.permission, "finance.categories.manage");
    assert.equal(section?.icon, "list");
  });
});
