import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import type { Cheque, ChequeTransitionInput } from "@falak/core/api/generated";
import { messages } from "../../../lib/i18n";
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
import { ChequeTransitionDialog } from "./ChequeTransitionDialog";

const DELIVERED_CHEQUE: Cheque = {
  id: "chq-1",
  site_id: "site-1",
  direction: "issued",
  purpose: "payment",
  serial: "100001",
  bank_code: "melli",
  currency: "IRR",
  amount_minor_units: 250000000,
  issue_date: "2026-12-01",
  due_date: "2026-12-20",
  status: "delivered",
  status_at: "2026-12-01T10:00:00Z",
  sayad_registered_at: "2026-12-01T10:00:00Z",
  sayad_confirmed_at: null,
  allowed_actions: ["clear", "bounce", "return"],
  attachments: [],
  extras: {},
  version: 3,
  created_by_subject: "sub-1",
  created_at: "2026-12-01T10:00:00Z",
  updated_at: "2026-12-01T10:00:00Z",
};

const RECEIVED_CONFIRMED_CHEQUE: Cheque = {
  ...DELIVERED_CHEQUE,
  id: "chq-rec-1",
  direction: "received",
  status: "confirmed",
  sayad_confirmed_at: "2026-12-01T10:00:00Z",
  allowed_actions: ["deposit", "transfer", "return"],
};

describe("ChequeTransitionDialog", () => {
  const origTransition = opsApi.transitionCheque.bind(opsApi);
  const origListParties = opsApi.listParties.bind(opsApi);

  afterEach(() => {
    cleanup();
    opsApi.transitionCheque = origTransition;
    opsApi.listParties = origListParties;
  });

  it("requires a reason on bounce before sending a request", () => {
    let called = false;
    opsApi.transitionCheque = async () => {
      called = true;
      return DELIVERED_CHEQUE;
    };

    renderWithProviders(
      <ChequeTransitionDialog
        cheque={DELIVERED_CHEQUE}
        kind="bounce"
        onClose={() => {}}
      />,
      { queryClient: makeTestQueryClient() },
    );

    const dialog = screen.getByRole("dialog");
    fireEvent.click(
      within(dialog).getByRole("button", {
        name: messages.fa.chequesActionBounce,
      }),
    );
    assert.ok(within(dialog).getByText(messages.fa.chequesReasonRequired));
    assert.equal(called, false);
  });

  it("renders AlertDialog warning for owner reverse_bounce", () => {
    renderWithProviders(
      <ChequeTransitionDialog
        cheque={{
          ...DELIVERED_CHEQUE,
          status: "cleared",
          allowed_actions: ["reverse_bounce"],
        }}
        kind="reverse_bounce"
        onClose={() => {}}
      />,
      { queryClient: makeTestQueryClient() },
    );

    const dialog = screen.getByRole("alertdialog");
    assert.ok(within(dialog).getByText(messages.fa.chequesReverseBounceTitle));
    assert.ok(
      within(dialog).getByText(messages.fa.chequesReverseBounceWarning),
    );
  });

  it("submits deliver with expected_version and closes", async () => {
    let sentBody: unknown = null;
    let closed = false;
    opsApi.transitionCheque = async (_id, body) => {
      sentBody = body;
      return { ...DELIVERED_CHEQUE, status: "delivered", version: 4 };
    };

    renderWithProviders(
      <ChequeTransitionDialog
        cheque={{
          ...DELIVERED_CHEQUE,
          status: "registered",
          allowed_actions: ["deliver"],
        }}
        kind="deliver"
        onClose={() => {
          closed = true;
        }}
      />,
      { queryClient: makeTestQueryClient() },
    );

    const dialog = screen.getByRole("dialog");
    fireEvent.click(
      within(dialog).getByRole("button", {
        name: messages.fa.chequesActionDeliver,
      }),
    );
    await new Promise((r) => setTimeout(r, 20));
    assert.deepEqual(sentBody, { kind: "deliver", expected_version: 3 });
    assert.equal(closed, true);
  });

  it("omits supplier_payment when transfer payment toggle is off", async () => {
    seedTestSession(["finance.payments.record"]);
    opsApi.listParties = async () => ({
      items: [],
      page: 1,
      page_size: 20,
      total: 0,
    });
    const captured: { body: ChequeTransitionInput | null } = { body: null };
    opsApi.transitionCheque = async (_id, body) => {
      captured.body = body;
      return { ...RECEIVED_CONFIRMED_CHEQUE, status: "transferred" };
    };

    renderWithProviders(
      <ChequeTransitionDialog
        cheque={RECEIVED_CONFIRMED_CHEQUE}
        kind="transfer"
        onClose={() => {}}
      />,
      { queryClient: makeTestQueryClient() },
    );

    const dialog = screen.getByRole("dialog");
    assert.ok(
      within(dialog).getByText(messages.fa.chequesTransferRecordPayment),
    );
    fireEvent.click(
      within(dialog).getByRole("button", {
        name: messages.fa.chequesActionTransfer,
      }),
    );
    await new Promise((r) => setTimeout(r, 20));
    assert.equal(captured.body?.kind, "transfer");
    assert.equal(captured.body?.supplier_payment, undefined);
  });

  it("sends supplier_payment payload when enabled on received cheque transfer", async () => {
    seedTestSession(["finance.payments.record"]);
    opsApi.listParties = async () => ({
      items: [],
      page: 1,
      page_size: 20,
      total: 0,
    });
    const captured: { body: ChequeTransitionInput | null } = { body: null };
    opsApi.transitionCheque = async (_id, body) => {
      captured.body = body;
      return { ...RECEIVED_CONFIRMED_CHEQUE, status: "transferred" };
    };

    renderWithProviders(
      <ChequeTransitionDialog
        cheque={RECEIVED_CONFIRMED_CHEQUE}
        kind="transfer"
        onClose={() => {}}
      />,
      { queryClient: makeTestQueryClient() },
    );

    const dialog = screen.getByRole("dialog");
    fireEvent.click(
      within(dialog).getByRole("checkbox", {
        name: messages.fa.chequesTransferRecordPayment,
      }),
    );
    fireEvent.change(
      within(dialog).getByLabelText(
        messages.fa.chequesTransferPaymentReference,
      ),
      { target: { value: "REF-42" } },
    );
    fireEvent.change(
      within(dialog).getByLabelText(messages.fa.chequesTransferPaymentNote),
      { target: { value: "Paid supplier" } },
    );
    fireEvent.click(
      within(dialog).getByRole("button", {
        name: messages.fa.chequesActionTransfer,
      }),
    );
    await new Promise((r) => setTimeout(r, 20));

    assert.equal(captured.body?.kind, "transfer");
    const sp = captured.body?.supplier_payment;
    assert.ok(sp);
    assert.equal(sp.amount, "25000000");
    assert.equal(sp.reference, "REF-42");
    assert.equal(sp.note, "Paid supplier");
    assert.equal(typeof sp.idempotency_key, "string");
    assert.ok((sp.idempotency_key ?? "").length > 0);
    assert.match(sp.paid_at ?? "", /^\d{4}-\d{2}-\d{2}T12:00:00\+03:30$/);
  });

  it("hides supplier_payment option without finance.payments.record", () => {
    seedTestSession(["finance.cheques.settle"]);
    opsApi.listParties = async () => ({
      items: [],
      page: 1,
      page_size: 20,
      total: 0,
    });

    renderWithProviders(
      <ChequeTransitionDialog
        cheque={RECEIVED_CONFIRMED_CHEQUE}
        kind="transfer"
        onClose={() => {}}
      />,
      { queryClient: makeTestQueryClient() },
    );

    const dialog = screen.getByRole("dialog");
    assert.equal(
      within(dialog).queryByText(messages.fa.chequesTransferRecordPayment),
      null,
    );
  });
});
