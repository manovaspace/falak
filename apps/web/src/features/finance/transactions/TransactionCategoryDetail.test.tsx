import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { OpsApiError } from "@falak/core";
import FinanceCategoryDetailRoute from "../../../app/(ops)/finance/categories/[id]/page";
import { messages } from "../../../lib/i18n";
import { opsApi } from "../../../shared/api";
import {
  cleanup,
  fireEvent,
  makeTestQueryClient,
  renderWithProviders,
  renderWithRouter,
  resetTestSession,
  screen,
  seedTestSession,
  within,
} from "../../../test/render";
import { transactionCategoryKeys } from "../api/keys";
import {
  CORE_FIELD_TOGGLE_KEYS,
  type TransactionCategory,
} from "../model/categories";
import { CategoryForm } from "./CategoryForm";
import { CORE_FIELD_TOGGLE_LABEL_KEYS } from "./category-helpers";
import TransactionCategoryDetailPage from "./TransactionCategoryDetailPage";
import { TransactionCategoryDetailSheet } from "./TransactionCategoryDetailSheet";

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

describe("CategoryForm, TransactionCategoryDetailSheet and TransactionCategoryDetailPage", () => {
  const origListCats = opsApi.listTransactionCategories.bind(opsApi);
  const origListTransactions = opsApi.listTransactions.bind(opsApi);

  afterEach(() => {
    cleanup();
    resetTestSession();
    opsApi.listTransactionCategories = origListCats;
    opsApi.listTransactions = origListTransactions;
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

  it("CategoryForm renders 6 core-field toggles, eligible parents, and maps server errors", async () => {
    const depth3: TransactionCategory = {
      ...SAMPLE_CATEGORIES[0]!,
      id: "cat-3",
      parent_id: "cat-2",
      depth: 3,
      name_fa: "سطح سه",
      name_en: "Level three",
    };

    renderWithProviders(
      <CategoryForm
        formId="cat-form"
        idPrefix="cat"
        categories={[...SAMPLE_CATEGORIES, depth3]}
        pending={false}
        onSubmit={async () => {
          throw new OpsApiError(
            "RAW SERVER TEXT",
            409,
            undefined,
            "expense_category_nature_locked",
          );
        }}
      />,
    );

    for (const key of CORE_FIELD_TOGGLE_KEYS) {
      assert.ok(
        screen.getByRole("radiogroup", {
          name: messages.fa[CORE_FIELD_TOGGLE_LABEL_KEYS[key]],
        }),
      );
    }
    assert.ok(screen.getByText(messages.fa.categoryStandardCode));

    fireEvent.change(
      screen.getByLabelText(new RegExp(messages.fa.transactionCategoryNameFA)),
      { target: { value: "تست" } },
    );
    fireEvent.change(
      screen.getByLabelText(new RegExp(messages.fa.transactionCategoryNameEN)),
      { target: { value: "Test" } },
    );

    const form = document.querySelector("form#cat-form");
    assert.ok(form);
    fireEvent.submit(form);

    const alert = await screen.findByRole("alert");
    assert.ok(
      alert.textContent?.includes(messages.fa.categoryNatureLockedError),
    );
    assert.equal(alert.textContent?.includes("RAW SERVER TEXT"), false);
  });

  it("TransactionCategoryDetailSheet gates edit, archive confirmation, and category transactions", () => {
    seedTestSession(["finance.categories.manage"]);
    renderWithRouter(
      <TransactionCategoryDetailSheet
        categoryId="cat-1"
        category={SAMPLE_CATEGORIES[0]}
        categories={SAMPLE_CATEGORIES}
        listPending={false}
        listError={false}
        onRetryList={() => {}}
        onClose={() => {}}
        onMissing={() => {}}
      />,
      { queryClient: seedCategories(true) },
    );

    const dialog = screen.getByRole("dialog");
    assert.ok(dialog.className.includes("max-md:h-dvh"));
    assert.ok(within(dialog).getByRole("button", { name: messages.fa.edit }));
    assert.equal(
      within(dialog).queryByText(messages.fa.transactionsInCategory),
      null,
    );

    fireEvent.click(
      within(dialog).getByRole("button", {
        name: new RegExp(messages.fa.status),
      }),
    );
    const statusSheet = screen.getByRole("dialog", {
      name: messages.fa.categoryStatusTitle,
    });
    const commitBtn = within(statusSheet).getByRole("button", {
      name: messages.fa.activateCategory,
    }) as HTMLButtonElement;
    assert.equal(commitBtn.disabled, true);
    fireEvent.click(
      within(statusSheet).getByRole("radio", {
        name: new RegExp(messages.fa.inactive),
      }),
    );
    assert.ok(
      within(statusSheet).getByText(messages.fa.deactivateCategoryBody),
    );

    cleanup();
    resetTestSession();

    seedTestSession(["finance.entries.read"]);
    renderWithRouter(
      <TransactionCategoryDetailSheet
        categoryId="cat-1"
        category={SAMPLE_CATEGORIES[0]}
        categories={SAMPLE_CATEGORIES}
        listPending={false}
        listError={false}
        onRetryList={() => {}}
        onClose={() => {}}
        onMissing={() => {}}
      />,
      { queryClient: seedCategories(false) },
    );
    const readOnlyDialog = screen.getByRole("dialog");
    assert.equal(
      within(readOnlyDialog).queryByRole("button", { name: messages.fa.edit }),
      null,
    );
    assert.ok(
      within(readOnlyDialog).getByText(messages.fa.transactionsInCategory),
    );
  });

  it("TransactionCategoryDetailPage filters transactions by category_id and renders detail route", async () => {
    seedTestSession(["finance.categories.manage", "finance.entries.read"]);
    const queryClient = seedCategories(true);
    let capturedCategoryId: string | undefined;
    opsApi.listTransactions = async (query) => {
      capturedCategoryId = query?.category_id;
      return { items: [], page: 1, page_size: 20, total: 0 };
    };

    renderWithRouter(<TransactionCategoryDetailPage id="cat-1" />, {
      queryClient,
    });
    await screen.findByText(messages.fa.empty);
    assert.equal(capturedCategoryId, "cat-1");

    cleanup();

    const detailRouteEl = await FinanceCategoryDetailRoute({
      params: Promise.resolve({ id: "cat-1" }),
    });
    renderWithRouter(detailRouteEl, { queryClient });
    assert.ok(screen.getByRole("heading", { name: "مواد اولیه" }));
  });
});
