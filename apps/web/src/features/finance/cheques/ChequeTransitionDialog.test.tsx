import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import type { Cheque } from "@falak/core/api/generated";
import { messages } from "../../../lib/i18n";
import { opsApi } from "../../../shared/api";
import {
  cleanup,
  fireEvent,
  makeTestQueryClient,
  renderWithProviders,
  screen,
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

describe("ChequeTransitionDialog", () => {
  const origTransition = opsApi.transitionCheque.bind(opsApi);

  afterEach(() => {
    cleanup();
    opsApi.transitionCheque = origTransition;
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
});
