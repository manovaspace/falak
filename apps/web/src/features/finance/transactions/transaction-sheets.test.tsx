import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { messages } from "../../../lib/i18n";
import type { TransactionPayment } from "../../../lib/store";
import { opsApi } from "../../../shared/api";
import {
  cleanup,
  fireEvent,
  makeTestQueryClient,
  renderWithProviders,
  screen,
  within,
} from "../../../test/render";
import { TransactionCategoryDialog } from "./TransactionCategoryDialog";
import { VoidPaymentSheet } from "./VoidPaymentSheet";

const SAMPLE_PAYMENT: TransactionPayment = {
  id: "pay-1",
  amount: 40000,
  paidAt: "2026-11-01T10:00:00Z",
  recordedAt: "2026-11-01T10:00:00Z",
  method: "card",
  recordedByName: "علی",
};

describe("transaction sheets footer standard", () => {
  const origCreateCategory = opsApi.createTransactionCategory.bind(opsApi);

  afterEach(() => {
    cleanup();
    opsApi.createTransactionCategory = origCreateCategory;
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

  it("TransactionCategoryDialog renders as a full sheet with footer linked to the form", async () => {
    const queryClient = makeTestQueryClient();
    let createdPayload: Record<string, unknown> | undefined;
    opsApi.createTransactionCategory = async (body) => {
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
      <TransactionCategoryDialog open={true} onClose={() => {}} />,
      { queryClient },
    );

    const dialog = screen.getByRole("dialog");
    assert.ok(dialog.className.includes("max-md:h-dvh"));

    const saveBtn = within(dialog).getByRole("button", {
      name: messages.fa.save,
    }) as HTMLButtonElement;
    assert.equal(saveBtn.getAttribute("form"), "transaction-category-form");
    assert.equal(saveBtn.disabled, true);

    const faInput = within(dialog).getByLabelText(
      new RegExp(messages.fa.transactionCategoryNameFA),
    );
    const enInput = within(dialog).getByLabelText(
      new RegExp(messages.fa.transactionCategoryNameEN),
    );
    fireEvent.change(faInput, { target: { value: "لبنیات" } });
    fireEvent.change(enInput, { target: { value: "Dairy" } });
    assert.equal(saveBtn.disabled, false);

    const form = dialog.querySelector("form#transaction-category-form");
    assert.ok(form);
    fireEvent.submit(form);
    await new Promise((resolve) => setTimeout(resolve, 30));
    assert.equal(createdPayload?.name_fa, "لبنیات");
    assert.equal(createdPayload?.name_en, "Dairy");
  });
});
