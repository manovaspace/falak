import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { OpsApiError } from "@falak/core";
import { waitFor } from "@testing-library/react";
import { messages } from "../../../lib/i18n";
import { GENERAL_PAYMENT_METHODS } from "../../../lib/payment-rules";
import type { Transaction } from "../../../lib/store";
import { opsApi } from "../../../shared/api";
import {
  cleanup,
  fireEvent,
  makeTestQueryClient,
  renderWithProviders,
  screen,
  seedTestSession,
  within,
} from "../../../test/render";
import {
  financePaymentKeys,
  moneyAccountKeys,
  transactionKeys,
} from "../api/keys";
import { PaymentSheet } from "./PaymentSheet";

const SAMPLE_TRANSACTION = {
  id: "exp-1",
  version: 1,
  title: "خرید",
  categoryId: "cat-1",
  amount: 100000,
  paid: 20000,
  remaining: 80000,
  status: "partial",
  isOverdue: false,
  payments: [],
  purchaseAt: "2026-11-01T10:00:00Z",
  uploaderSubject: "u1",
} as unknown as Transaction;

describe("PaymentSheet refusal copy and controls", () => {
  const origListMoney = opsApi.listMoneyAccounts.bind(opsApi);
  const origListCheques = opsApi.listCheques.bind(opsApi);
  const origAddPaymentAttachment = opsApi.addPaymentAttachment.bind(opsApi);

  afterEach(() => {
    cleanup();
    opsApi.listMoneyAccounts = origListMoney;
    opsApi.listCheques = origListCheques;
    opsApi.addPaymentAttachment = origAddPaymentAttachment;
  });

  function makeClient() {
    const queryClient = makeTestQueryClient();
    queryClient.setQueryData(moneyAccountKeys.list("", false), []);
    opsApi.listMoneyAccounts = async () => [];
    return queryClient;
  }

  it("maps payment_exceeds_remaining to localized copy and never shows raw server message", async () => {
    renderWithProviders(
      <PaymentSheet
        transaction={SAMPLE_TRANSACTION}
        open={true}
        onOpenChange={() => {}}
        onSubmit={async () => {
          throw new OpsApiError(
            "RAW ENGLISH SERVER TEXT",
            409,
            undefined,
            "payment_exceeds_remaining",
          );
        }}
      />,
      { queryClient: makeClient() },
    );

    const dialog = screen.getByRole("dialog");
    const submitBtn = within(dialog).getByRole("button", {
      name: new RegExp(messages.fa.submitPayment),
    });
    fireEvent.click(submitBtn);

    await new Promise((resolve) => setTimeout(resolve, 20));
    assert.ok(within(dialog).getByText(messages.fa.paymentExceedsRemaining));
    assert.equal(
      dialog.textContent?.includes("RAW ENGLISH SERVER TEXT"),
      false,
    );
  });

  it("renders kit WheelDateTimePicker (no native date inputs) and 44px touch buttons for pills", () => {
    renderWithProviders(
      <PaymentSheet
        transaction={SAMPLE_TRANSACTION}
        open={true}
        onOpenChange={() => {}}
        onSubmit={async () => {}}
      />,
      { queryClient: makeClient() },
    );

    const dialog = screen.getByRole("dialog");
    assert.equal(
      dialog.querySelector('input[type="date"], input[type="datetime-local"]'),
      null,
    );
    assert.ok(within(dialog).getByText(messages.fa.paymentDate));

    for (const label of [
      messages.fa.paymentChipFull,
      messages.fa.paymentChipHalf,
      messages.fa.paymentChipPlusMillion,
    ]) {
      const btn = within(dialog).getByRole("button", { name: label });
      assert.ok(
        btn.classList.contains("h-11") || btn.classList.contains("min-h-11"),
      );
      assert.equal(btn.getAttribute("data-size"), "touch");
    }

    const methodTrigger = within(dialog).getByRole("combobox", {
      name: messages.fa.paymentMethod,
    });
    assert.ok(methodTrigger);
    fireEvent.click(methodTrigger);
    const options = screen.getAllByRole("option");
    assert.equal(options.length, GENERAL_PAYMENT_METHODS.length);
  });

  it("picks a drafted leaf for method cheque, locks amount/account, and sends chequeId", async () => {
    seedTestSession(["finance.cheques.read", "finance.payments.record"]);
    opsApi.listCheques = async () => ({
      items: [
        {
          id: "chq-leaf-1",
          site_id: "site-1",
          direction: "issued",
          purpose: "payment",
          serial: "900001",
          bank_code: "melli",
          money_account_id: "acc-1",
          money_account_label: "بانک ملی",
          currency: "IRR",
          amount_minor_units: 500000,
          issue_date: "2026-12-01",
          due_date: "2026-12-20",
          status: "drafted",
          status_at: "2026-12-01T10:00:00Z",
          sayad_registered_at: null,
          sayad_confirmed_at: null,
          allowed_actions: ["register"],
          attachments: [],
          extras: {},
          version: 1,
          created_by_subject: "sub-1",
          created_at: "2026-12-01T10:00:00Z",
          updated_at: "2026-12-01T10:00:00Z",
        },
      ],
      page: 1,
      page_size: 50,
      total: 1,
    });
    let submitted: unknown = null;
    renderWithProviders(
      <PaymentSheet
        transaction={SAMPLE_TRANSACTION}
        open={true}
        onOpenChange={() => {}}
        onSubmit={async (input) => {
          submitted = input;
        }}
      />,
      { queryClient: makeClient() },
    );

    const dialog = screen.getByRole("dialog");
    fireEvent.click(
      within(dialog).getByRole("combobox", {
        name: messages.fa.paymentMethod,
      }),
    );
    fireEvent.click(
      await screen.findByRole("option", {
        name: messages.fa.paymentMethodCheque,
      }),
    );
    fireEvent.click(
      within(dialog).getByRole("button", {
        name: new RegExp(messages.fa.chequePayPickIssued),
      }),
    );
    await waitFor(() => {
      assert.ok(screen.getByText("900001"));
    });
    fireEvent.click(screen.getByText("900001"));

    await waitFor(() => {
      assert.ok(within(dialog).getByText(messages.fa.chequePayLockedNote));
    });

    fireEvent.click(
      within(dialog).getByRole("button", {
        name: new RegExp(messages.fa.submitPayment),
      }),
    );
    await waitFor(() => {
      assert.ok(submitted);
    });
    assert.equal((submitted as { chequeId?: string }).chequeId, "chq-leaf-1");
    assert.equal((submitted as { amount?: number }).amount, 50000);
  });

  it("maps cheque_already_linked_to_payment and keeps sheet open", async () => {
    seedTestSession(["finance.cheques.read", "finance.payments.record"]);
    opsApi.listCheques = async () => ({
      items: [
        {
          id: "chq-leaf-2",
          site_id: "site-1",
          direction: "issued",
          purpose: "payment",
          serial: "900002",
          bank_code: "melli",
          money_account_id: "acc-1",
          money_account_label: "بانک ملی",
          currency: "IRR",
          amount_minor_units: 500000,
          issue_date: "2026-12-01",
          due_date: "2026-12-20",
          status: "drafted",
          status_at: "2026-12-01T10:00:00Z",
          sayad_registered_at: null,
          sayad_confirmed_at: null,
          allowed_actions: ["register"],
          attachments: [],
          extras: {},
          version: 1,
          created_by_subject: "sub-1",
          created_at: "2026-12-01T10:00:00Z",
          updated_at: "2026-12-01T10:00:00Z",
        },
      ],
      page: 1,
      page_size: 50,
      total: 1,
    });
    let closed = false;
    renderWithProviders(
      <PaymentSheet
        transaction={SAMPLE_TRANSACTION}
        open={true}
        onOpenChange={(next) => {
          if (!next) closed = true;
        }}
        onSubmit={async () => {
          throw new OpsApiError(
            "x",
            409,
            undefined,
            "cheque_already_linked_to_payment",
          );
        }}
      />,
      { queryClient: makeClient() },
    );

    const dialog = screen.getByRole("dialog");
    fireEvent.click(
      within(dialog).getByRole("combobox", {
        name: messages.fa.paymentMethod,
      }),
    );
    fireEvent.click(
      await screen.findByRole("option", {
        name: messages.fa.paymentMethodCheque,
      }),
    );
    fireEvent.click(
      within(dialog).getByRole("button", {
        name: new RegExp(messages.fa.chequePayPickIssued),
      }),
    );
    await waitFor(() => {
      assert.ok(screen.getByText("900002"));
    });
    fireEvent.click(screen.getByText("900002"));
    fireEvent.click(
      within(dialog).getByRole("button", {
        name: new RegExp(messages.fa.submitPayment),
      }),
    );
    await waitFor(() => {
      assert.ok(within(dialog).getByText(messages.fa.chequePayAlreadyLinked));
    });
    assert.equal(closed, false);
  });

  it("maps payment_idempotency_key_conflict and rotates the key for retry", async () => {
    const keys: string[] = [];
    renderWithProviders(
      <PaymentSheet
        transaction={SAMPLE_TRANSACTION}
        open={true}
        onOpenChange={() => {}}
        onSubmit={async (input) => {
          keys.push(input.idempotencyKey);
          if (keys.length === 1) {
            throw new OpsApiError(
              "conflict",
              409,
              undefined,
              "payment_idempotency_key_conflict",
            );
          }
        }}
      />,
      { queryClient: makeClient() },
    );

    const dialog = screen.getByRole("dialog");
    const submitBtn = within(dialog).getByRole("button", {
      name: new RegExp(messages.fa.submitPayment),
    });
    fireEvent.click(submitBtn);
    await waitFor(() => {
      assert.ok(
        within(dialog).getByText(messages.fa.paymentIdempotencyConflict),
      );
    });

    fireEvent.click(submitBtn);
    await waitFor(() => {
      assert.equal(keys.length, 2);
    });
    assert.notEqual(keys[0], keys[1]);
  });

  it("maps expense_voided and payroll_entry_managed to specific localized copy", async () => {
    for (const [code, expected] of [
      ["expense_voided", messages.fa.paymentEntryVoided],
      ["payroll_entry_managed", messages.fa.paymentPayrollManaged],
    ] as const) {
      const { unmount } = renderWithProviders(
        <PaymentSheet
          transaction={SAMPLE_TRANSACTION}
          open={true}
          onOpenChange={() => {}}
          onSubmit={async () => {
            throw new OpsApiError("raw", 409, undefined, code);
          }}
        />,
        { queryClient: makeClient() },
      );

      const dialog = screen.getByRole("dialog");
      fireEvent.click(
        within(dialog).getByRole("button", {
          name: new RegExp(messages.fa.submitPayment),
        }),
      );
      await waitFor(() => {
        assert.ok(within(dialog).getByText(expected));
      });
      unmount();
    }
  });

  it("uploads queued attachments with the returned payment id and invalidates caches", async () => {
    const queryClient = makeClient();
    const invalidated: unknown[] = [];
    const origInvalidate = queryClient.invalidateQueries.bind(queryClient);
    queryClient.invalidateQueries = ((filters) => {
      invalidated.push(filters?.queryKey);
      return origInvalidate(filters);
    }) as typeof queryClient.invalidateQueries;

    const uploaded: Array<{ paymentId: string; kind?: string; file: Blob }> =
      [];
    opsApi.addPaymentAttachment = async (paymentId, body) => {
      uploaded.push({ paymentId, kind: body.kind, file: body.file });
      return {
        id: "att-1",
        owner_type: "payment",
        owner_id: paymentId,
        kind: "receipt",
        caption: null,
        original_filename: body.file instanceof File ? body.file.name : "file",
        media_type: body.file.type,
        size_bytes: body.file.size,
        sha256: "abc",
        position: body.position ?? 0,
        created_by_subject: "u1",
        created_at: "2026-12-23T00:00:00Z",
      };
    };

    let closed = false;
    renderWithProviders(
      <PaymentSheet
        transaction={SAMPLE_TRANSACTION}
        open={true}
        onOpenChange={(next) => {
          if (!next) closed = true;
        }}
        onSubmit={async () => ({ id: "pay-42" })}
      />,
      { queryClient },
    );

    const dialog = screen.getByRole("dialog");
    const fileInput = dialog.querySelector('input[type="file"]');
    assert.ok(fileInput);
    const pdf = new File(["%PDF-1.4\n%test\n"], "receipt.pdf", {
      type: "application/pdf",
    });
    fireEvent.change(fileInput, { target: { files: [pdf] } });

    await waitFor(() => {
      assert.ok(within(dialog).getByText("receipt.pdf"));
    });

    fireEvent.click(
      within(dialog).getByRole("button", {
        name: new RegExp(messages.fa.submitPayment),
      }),
    );

    await waitFor(() => {
      assert.equal(uploaded.length, 1);
      assert.equal(closed, true);
      assert.ok(
        invalidated.some(
          (key) =>
            JSON.stringify(key) === JSON.stringify(financePaymentKeys.all),
        ),
      );
      assert.ok(
        invalidated.some(
          (key) => JSON.stringify(key) === JSON.stringify(transactionKeys.all),
        ),
      );
    });
    assert.equal(uploaded[0]?.paymentId, "pay-42");
    assert.equal(uploaded[0]?.kind, "receipt");
  });

  it("invalidates caches and keeps only failed files when a queued upload partially fails", async () => {
    const queryClient = makeClient();
    const invalidated: unknown[] = [];
    const origInvalidate = queryClient.invalidateQueries.bind(queryClient);
    queryClient.invalidateQueries = ((filters) => {
      invalidated.push(filters?.queryKey);
      return origInvalidate(filters);
    }) as typeof queryClient.invalidateQueries;

    let calls = 0;
    opsApi.addPaymentAttachment = async (paymentId, body) => {
      calls += 1;
      if (calls === 2) {
        throw new Error("upload failed");
      }
      return {
        id: `att-${calls}`,
        owner_type: "payment",
        owner_id: paymentId,
        kind: "receipt",
        caption: null,
        original_filename: body.file instanceof File ? body.file.name : "file",
        media_type: body.file.type,
        size_bytes: body.file.size,
        sha256: "abc",
        position: body.position ?? 0,
        created_by_subject: "u1",
        created_at: "2026-12-23T00:00:00Z",
      };
    };

    let closed = false;
    renderWithProviders(
      <PaymentSheet
        transaction={SAMPLE_TRANSACTION}
        open={true}
        onOpenChange={(next) => {
          if (!next) closed = true;
        }}
        onSubmit={async () => ({ id: "pay-43" })}
      />,
      { queryClient },
    );

    const dialog = screen.getByRole("dialog");
    const fileInput = dialog.querySelector('input[type="file"]');
    assert.ok(fileInput);
    const pdf1 = new File(["%PDF-1.4\n%one\n"], "first.pdf", {
      type: "application/pdf",
    });
    const pdf2 = new File(["%PDF-1.4\n%two\n"], "second.pdf", {
      type: "application/pdf",
    });
    fireEvent.change(fileInput, { target: { files: [pdf1, pdf2] } });

    await waitFor(() => {
      assert.ok(within(dialog).getByText("first.pdf"));
      assert.ok(within(dialog).getByText("second.pdf"));
    });

    fireEvent.click(
      within(dialog).getByRole("button", {
        name: new RegExp(messages.fa.submitPayment),
      }),
    );

    await waitFor(() => {
      assert.equal(calls, 2);
      assert.ok(within(dialog).getByText(messages.fa.paymentSavedAttachFailed));
      assert.ok(
        invalidated.some(
          (key) =>
            JSON.stringify(key) === JSON.stringify(financePaymentKeys.all),
        ),
      );
      assert.ok(
        invalidated.some(
          (key) => JSON.stringify(key) === JSON.stringify(transactionKeys.all),
        ),
      );
    });
    assert.equal(within(dialog).queryByText("first.pdf"), null);
    assert.ok(within(dialog).getByText("second.pdf"));
    assert.equal(closed, false);
  });
});
