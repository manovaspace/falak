import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { messages } from "../../../lib/i18n";
import type { Transaction } from "../../../lib/store";
import { entryEditFormFrom } from "../../../lib/transaction-edit";
import {
  cleanup,
  renderWithProviders,
  resetTestSession,
  screen,
} from "../../../test/render";
import type { TransactionCategory } from "../model/categories";
import { SalesCorrectionHint } from "./SalesCorrectionHint";
import { TransactionEditFields } from "./TransactionEditFields";
import type {
  EditPickerState,
  TransactionEditOptions,
} from "./use-transaction-edit-options";

const SALES_CORRECTION_CATEGORY: TransactionCategory = {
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

const OTHER_CATEGORY: TransactionCategory = {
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

function makeTransaction(type: "in" | "out", categoryId: string): Transaction {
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
  } as unknown as Transaction;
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

  it("shows the matching hint in TransactionEditFields for sales_correction and hides it for other categories", () => {
    const noop = () => {};
    const makeOptions = (
      selectedCategory: TransactionCategory,
    ): TransactionEditOptions => ({
      category: makeEditPickerState(),
      account: makeEditPickerState(),
      toAccount: makeEditPickerState(),
      provider: makeEditPickerState(),
      person: makeEditPickerState(),
      selectedCategory,
    });

    const inTransaction = makeTransaction("in", SALES_CORRECTION_CATEGORY.id);
    renderWithProviders(
      <TransactionEditFields
        transaction={inTransaction}
        form={entryEditFormFrom(inTransaction)}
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

    const outTransaction = makeTransaction("out", SALES_CORRECTION_CATEGORY.id);
    renderWithProviders(
      <TransactionEditFields
        transaction={outTransaction}
        form={entryEditFormFrom(outTransaction)}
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

    const otherTransaction = makeTransaction("out", OTHER_CATEGORY.id);
    renderWithProviders(
      <TransactionEditFields
        transaction={otherTransaction}
        form={entryEditFormFrom(otherTransaction)}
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
