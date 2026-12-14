import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { entryEditFormFrom } from "../../../lib/expense-edit";
import { messages } from "../../../lib/i18n";
import type { Expense } from "../../../lib/store";
import {
  cleanup,
  renderWithProviders,
  resetTestSession,
  screen,
} from "../../../test/render";
import type { ExpenseCategory } from "../model/categories";
import { ExpenseEditFields } from "./ExpenseEditFields";
import { SalesCorrectionHint } from "./SalesCorrectionHint";
import type {
  EditPickerState,
  ExpenseEditOptions,
} from "./use-expense-edit-options";

const SALES_CORRECTION_CATEGORY: ExpenseCategory = {
  id: "cat-sales-correction",
  parent_id: null,
  depth: 1,
  nature: "sales",
  nature_locked: true,
  slug: "sales-correction",
  name_fa: "اصلاح فروش",
  name_en: "Sales Correction",
  standard_category_code: "sales_correction",
  field_toggles: {
    counterparty: "optional",
    person: "hidden",
    site: "optional",
    item_lines: "hidden",
    attachment: "optional",
    period: "hidden",
  },
  sort_order: 1,
  is_active: true,
};

const OTHER_CATEGORY: ExpenseCategory = {
  ...SALES_CORRECTION_CATEGORY,
  id: "cat-ingredients",
  nature: "cost_of_sales",
  slug: "ingredients",
  name_fa: "مواد اولیه",
  name_en: "Ingredients",
  standard_category_code: "ingredients",
};

function makeEditPickerState(): EditPickerState {
  return {
    options: [],
    labelOf: () => undefined,
    query: "",
    setQuery: () => {},
    isLoading: false,
    isError: false,
    retry: () => {},
  };
}

function makeExpense(type: "in" | "out", categoryId: string): Expense {
  return {
    id: "e1",
    type,
    title: "اصلاح فروش",
    categoryId,
    amount: 1000,
    paid: 0,
    remaining: 1000,
    status: "unpaid",
    isOverdue: false,
    payments: [],
    purchaseAt: "2026-11-01T10:00:00Z",
    uploaderSubject: "u1",
  } as unknown as Expense;
}

describe("SalesCorrectionHint", () => {
  afterEach(() => {
    cleanup();
    resetTestSession();
  });

  it("renders incoming sales correction hint and typing-mistake guidance with status role in fa and en", () => {
    renderWithProviders(<SalesCorrectionHint direction="in" />, {
      locale: "fa",
    });
    const status = screen.getByRole("status");
    assert.equal(status.getAttribute("aria-live"), "polite");
    assert.ok(status.textContent?.includes(messages.fa.salesCorrectionHintIn));
    assert.ok(
      status.textContent?.includes(
        messages.fa.salesCorrectionTypingMistakeHint,
      ),
    );
    cleanup();

    renderWithProviders(<SalesCorrectionHint direction="in" />, {
      locale: "en",
    });
    const enStatus = screen.getByRole("status");
    assert.ok(
      enStatus.textContent?.includes(messages.en.salesCorrectionHintIn),
    );
    assert.ok(
      enStatus.textContent?.includes(
        messages.en.salesCorrectionTypingMistakeHint,
      ),
    );
  });

  it("renders outgoing sales correction hint and typing-mistake guidance", () => {
    renderWithProviders(<SalesCorrectionHint direction="out" />, {
      locale: "fa",
    });
    const status = screen.getByRole("status");
    assert.ok(status.textContent?.includes(messages.fa.salesCorrectionHintOut));
    assert.ok(
      status.textContent?.includes(
        messages.fa.salesCorrectionTypingMistakeHint,
      ),
    );
  });

  it("shows the matching hint in ExpenseEditFields for sales_correction and hides it for other categories", () => {
    const noop = () => {};
    const makeOptions = (
      selectedCategory: ExpenseCategory,
    ): ExpenseEditOptions => ({
      category: makeEditPickerState(),
      account: makeEditPickerState(),
      toAccount: makeEditPickerState(),
      provider: makeEditPickerState(),
      person: makeEditPickerState(),
      selectedCategory,
    });

    const inExpense = makeExpense("in", SALES_CORRECTION_CATEGORY.id);
    renderWithProviders(
      <ExpenseEditFields
        expense={inExpense}
        form={entryEditFormFrom(inExpense)}
        errors={{}}
        options={makeOptions(SALES_CORRECTION_CATEGORY)}
        picker={null}
        onPickerChange={noop}
        onFieldChange={noop}
      />,
      { locale: "fa" },
    );
    assert.ok(screen.getByText(messages.fa.salesCorrectionHintIn));
    assert.ok(screen.getByText(messages.fa.salesCorrectionTypingMistakeHint));
    cleanup();

    const outExpense = makeExpense("out", SALES_CORRECTION_CATEGORY.id);
    renderWithProviders(
      <ExpenseEditFields
        expense={outExpense}
        form={entryEditFormFrom(outExpense)}
        errors={{}}
        options={makeOptions(SALES_CORRECTION_CATEGORY)}
        picker={null}
        onPickerChange={noop}
        onFieldChange={noop}
      />,
      { locale: "fa" },
    );
    assert.ok(screen.getByText(messages.fa.salesCorrectionHintOut));
    assert.ok(screen.getByText(messages.fa.salesCorrectionTypingMistakeHint));
    cleanup();

    const otherExpense = makeExpense("out", OTHER_CATEGORY.id);
    renderWithProviders(
      <ExpenseEditFields
        expense={otherExpense}
        form={entryEditFormFrom(otherExpense)}
        errors={{}}
        options={makeOptions(OTHER_CATEGORY)}
        picker={null}
        onPickerChange={noop}
        onFieldChange={noop}
      />,
      { locale: "fa" },
    );
    assert.equal(
      screen.queryByText(messages.fa.salesCorrectionTypingMistakeHint),
      null,
    );
  });
});
