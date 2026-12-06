import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { messages } from "../../../lib/i18n";
import type { ExpensePayment } from "../../../lib/store";
import { opsApi } from "../../../shared/api";
import {
  cleanup,
  fireEvent,
  makeTestQueryClient,
  renderWithProviders,
  screen,
  within,
} from "../../../test/render";
import { ExpenseCategoryDialog } from "./ExpenseCategoryDialog";
import { VoidPaymentSheet } from "./VoidPaymentSheet";

const SAMPLE_PAYMENT: ExpensePayment = {
  id: "pay-1",
  amount: 40000,
  paidAt: "2026-11-01T10:00:00Z",
  recordedAt: "2026-11-01T10:00:00Z",
  method: "card",
  recordedByName: "علی",
};

describe("expense sheets footer standard", () => {
  const origCreateCategory = opsApi.createExpenseCategory.bind(opsApi);

  afterEach(() => {
    cleanup();
    opsApi.createExpenseCategory = origCreateCategory;
  });

  it("VoidPaymentSheet renders as a full sheet with footer buttons and requires a reason", async () => {
    const submitted: string[] = [];
    renderWithProviders(
      <VoidPaymentSheet
        payment={SAMPLE_PAYMENT}
        onClose={() => {}}
        onSubmit={async (reason) => {
          submitted.push(reason);
        }}
      />,
    );

    const dialog = screen.getByRole("dialog");
    assert.ok(dialog.className.includes("max-md:h-dvh"));

    const cancelBtn = within(dialog).getByRole("button", {
      name: messages.fa.cancel,
    });
    const voidBtn = within(dialog).getByRole("button", {
      name: messages.fa.voidPayment,
    }) as HTMLButtonElement;
    assert.ok(cancelBtn);
    assert.equal(voidBtn.disabled, true);

    const reasonInput = within(dialog).getByRole("textbox");
    fireEvent.change(reasonInput, { target: { value: "ثبت اشتباه" } });
    assert.equal(voidBtn.disabled, false);

    fireEvent.click(voidBtn);
    await new Promise((resolve) => setTimeout(resolve, 20));
    assert.deepEqual(submitted, ["ثبت اشتباه"]);
  });

  it("ExpenseCategoryDialog renders as a full sheet with footer linked to the form", async () => {
    const queryClient = makeTestQueryClient();
    let createdPayload: Record<string, unknown> | undefined;
    opsApi.createExpenseCategory = async (body) => {
      createdPayload = body as unknown as Record<string, unknown>;
      return {
        id: "cat-new",
        parent_id: null,
        depth: 1,
        nature: body.nature ?? "operating",
        nature_locked: false,
        slug: "test-cat",
        name_fa: body.name_fa,
        name_en: body.name_en,
        standard_category_code: null,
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
      };
    };

    renderWithProviders(
      <ExpenseCategoryDialog open={true} onClose={() => {}} />,
      { queryClient },
    );

    const dialog = screen.getByRole("dialog");
    assert.ok(dialog.className.includes("max-md:h-dvh"));

    const saveBtn = within(dialog).getByRole("button", {
      name: messages.fa.save,
    }) as HTMLButtonElement;
    assert.equal(saveBtn.getAttribute("form"), "expense-category-form");
    assert.equal(saveBtn.disabled, true);

    const faInput = within(dialog).getByLabelText(
      new RegExp(messages.fa.expenseCategoryNameFA),
    );
    const enInput = within(dialog).getByLabelText(
      new RegExp(messages.fa.expenseCategoryNameEN),
    );
    fireEvent.change(faInput, { target: { value: "لبنیات" } });
    fireEvent.change(enInput, { target: { value: "Dairy" } });
    assert.equal(saveBtn.disabled, false);

    const form = dialog.querySelector("form#expense-category-form");
    assert.ok(form);
    fireEvent.submit(form);
    await new Promise((resolve) => setTimeout(resolve, 30));
    assert.equal(createdPayload?.name_fa, "لبنیات");
    assert.equal(createdPayload?.name_en, "Dairy");
  });
});
