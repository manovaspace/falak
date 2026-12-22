import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { OpsApiError } from "@falak/core";
import { fireEvent, screen, waitFor } from "@testing-library/react";
import { messages } from "../../../lib/i18n";
import { opsApi } from "../../../shared/api";
import {
  cleanup,
  makeTestQueryClient,
  renderWithProviders,
  resetTestSession,
  seedTestSession,
} from "../../../test/render";
import { tipKeys } from "../api/tips";
import { TipsSheet } from "./TipsSheet";

describe("TipsSheet", () => {
  const origGetBalances = opsApi.getTipBalances.bind(opsApi);
  const origListPayouts = opsApi.listTipPayouts.bind(opsApi);
  const origPreviewSplit = opsApi.previewTipSplit.bind(opsApi);
  const origCreatePayout = opsApi.createTipPayout.bind(opsApi);
  const origLookupParties = opsApi.lookupParties.bind(opsApi);

  afterEach(() => {
    cleanup();
    resetTestSession();
    opsApi.getTipBalances = origGetBalances;
    opsApi.listTipPayouts = origListPayouts;
    opsApi.previewTipSplit = origPreviewSplit;
    opsApi.createTipPayout = origCreatePayout;
    opsApi.lookupParties = origLookupParties;
  });

  it("shows active site, Toman unit, and pays a person in cash inside one sheet with stable idempotencyKey", async () => {
    seedTestSession(["sales.tips.payout", "sales.day_close.read"]);
    const queryClient = makeTestQueryClient();
    const balances = {
      site_id: "site-1",
      shared_minor: 0,
      persons: [
        { party_id: "p1", party_name: "علی", amount_minor: 200000 },
        { party_id: "p2", party_name: "مریم", amount_minor: 0 },
      ],
    };
    queryClient.setQueryData(tipKeys.balances("site-1"), balances);
    opsApi.getTipBalances = async () => balances;

    const calls: Array<Record<string, unknown>> = [];
    let shouldFail = true;
    opsApi.createTipPayout = async (body) => {
      calls.push(body as unknown as Record<string, unknown>);
      if (shouldFail) {
        throw new OpsApiError("RAW TIP ERROR", 409, undefined, "conflict");
      }
      return {
        id: "tp-cash",
        site_id: body.site_id,
        pool: "person",
        kind: "cash",
        split_mode: "direct",
        total_minor: 200000,
        idempotency_key: body.idempotency_key,
        actor_subject: "sub-1",
        created_at: "2026-12-21T10:00:00Z",
        lines: [{ recipient_party_id: "p1", amount_minor: 200000 }],
      };
    };

    renderWithProviders(
      <TipsSheet
        open
        onClose={() => {}}
        sites={[{ id: "site-1", name: "شعبه اصلی" }]}
      />,
      { queryClient },
    );

    assert.ok(screen.getByText("شعبه اصلی"));
    assert.ok(screen.getByText("علی"));
    assert.equal(screen.queryByText("مریم"), null);
    assert.ok(screen.getByText(messages.fa.toman));

    fireEvent.click(
      screen.getByRole("button", { name: messages.fa.tipsPayCash }),
    );
    const confirmBtn = await screen.findByRole("button", {
      name: messages.fa.tipsPayCash,
    });
    fireEvent.click(confirmBtn);

    const alert = await screen.findByRole("alert");
    assert.equal(alert.textContent?.includes("RAW TIP ERROR"), false);

    shouldFail = false;
    fireEvent.click(confirmBtn);
    await waitFor(() => {
      assert.equal(calls.length, 2);
      assert.equal(calls[0]?.pool, "person");
      assert.equal(calls[0]?.kind, "cash");
      assert.equal(calls[0]?.idempotency_key, calls[1]?.idempotency_key);
    });
  });

  it("allows paying a shared-only site by sourcing recipients from parties/lookup", async () => {
    seedTestSession([
      "sales.tips.payout",
      "sales.day_close.read",
      "parties.names.read",
    ]);
    const queryClient = makeTestQueryClient();
    const balances = {
      site_id: "site-salman",
      shared_minor: 3000000,
      persons: [],
    };
    queryClient.setQueryData(tipKeys.balances("site-salman"), balances);
    opsApi.getTipBalances = async () => balances;
    opsApi.lookupParties = async () => ({
      items: [
        {
          id: "p1",
          name: "علی",
          type: "person",
          status: "active",
          roles: ["staff"],
        },
        {
          id: "p2",
          name: "مریم",
          type: "person",
          status: "active",
          roles: ["staff"],
        },
      ],
      has_more: false,
    });
    opsApi.createTipPayout = async (body) => ({
      id: "tp-1",
      site_id: body.site_id,
      pool: "shared",
      kind: "cash",
      split_mode: "equal",
      total_minor: 3000000,
      idempotency_key: body.idempotency_key,
      actor_subject: "sub-1",
      created_at: "2026-12-21T10:00:00Z",
      lines: [
        { recipient_party_id: "p1", amount_minor: 1500000 },
        { recipient_party_id: "p2", amount_minor: 1500000 },
      ],
    });

    renderWithProviders(
      <TipsSheet
        open
        onClose={() => {}}
        sites={[{ id: "site-salman", name: "شعبه سلمان" }]}
      />,
      { queryClient },
    );

    const openSharedBtn = screen.getByRole("button", {
      name: messages.fa.tipsPayShared,
    });
    fireEvent.click(openSharedBtn);

    const aliCheckbox = await screen.findByLabelText("علی");
    const maryamCheckbox = await screen.findByLabelText("مریم");
    fireEvent.click(aliCheckbox);
    fireEvent.click(maryamCheckbox);

    fireEvent.click(
      screen.getByRole("button", { name: messages.fa.tipsSubmit }),
    );
    await waitFor(() => {
      assert.ok(screen.getAllByText(messages.fa.tipsResultTitle).length > 0);
      assert.ok(screen.getByText("علی"));
      assert.ok(screen.getByText("مریم"));
    });
  });

  it("renders payout history tab with recent payouts and empty state", async () => {
    seedTestSession(["sales.tips.payout", "sales.day_close.read"]);
    const queryClient = makeTestQueryClient();
    const balances = {
      site_id: "site-1",
      shared_minor: 0,
      persons: [],
    };
    queryClient.setQueryData(tipKeys.balances("site-1"), balances);
    opsApi.getTipBalances = async () => balances;
    opsApi.listTipPayouts = async () => [
      {
        id: "tp-hist-1",
        site_id: "site-1",
        pool: "shared",
        kind: "cash",
        split_mode: "equal",
        total_minor: 2000000,
        idempotency_key: "k-1",
        actor_subject: "sub-1",
        created_at: "2026-12-21T10:00:00Z",
        lines: [
          { recipient_party_id: "p1", amount_minor: 1000000 },
          { recipient_party_id: "p2", amount_minor: 1000000 },
        ],
      },
    ];

    renderWithProviders(
      <TipsSheet
        open
        onClose={() => {}}
        sites={[{ id: "site-1", name: "شعبه اصلی" }]}
      />,
      { queryClient },
    );

    fireEvent.click(
      screen.getByRole("radio", { name: messages.fa.tipsTabHistory }),
    );

    await waitFor(() => {
      assert.ok(screen.getByText(messages.fa.toman));
      assert.ok(screen.getByText(/برابر/));
      assert.ok(screen.getByText(/۲ نفر/));
    });
  });

  it("shows dry-run empty history state when site has no payouts", async () => {
    seedTestSession(["sales.tips.payout", "sales.day_close.read"]);
    const queryClient = makeTestQueryClient();
    const balances = {
      site_id: "site-empty",
      shared_minor: 0,
      persons: [],
    };
    queryClient.setQueryData(tipKeys.balances("site-empty"), balances);
    opsApi.getTipBalances = async () => balances;
    opsApi.listTipPayouts = async () => [];

    renderWithProviders(
      <TipsSheet
        open
        onClose={() => {}}
        sites={[{ id: "site-empty", name: "شعبه خالی" }]}
      />,
      { queryClient },
    );

    fireEvent.click(
      screen.getByRole("radio", { name: messages.fa.tipsTabHistory }),
    );

    await waitFor(() => {
      assert.ok(screen.getByText(messages.fa.tipsHistoryEmpty));
    });
  });

  it("previews shared split allocation lines before submitting", async () => {
    seedTestSession([
      "sales.tips.payout",
      "sales.day_close.read",
      "parties.names.read",
    ]);
    const queryClient = makeTestQueryClient();
    const balances = {
      site_id: "site-prev",
      shared_minor: 3000000,
      persons: [],
    };
    queryClient.setQueryData(tipKeys.balances("site-prev"), balances);
    opsApi.getTipBalances = async () => balances;
    opsApi.lookupParties = async () => ({
      items: [
        {
          id: "p1",
          name: "علی",
          type: "person",
          status: "active",
          roles: ["staff"],
        },
        {
          id: "p2",
          name: "مریم",
          type: "person",
          status: "active",
          roles: ["staff"],
        },
      ],
      has_more: false,
    });

    const previewCalls: Array<Record<string, unknown>> = [];
    opsApi.previewTipSplit = async (body) => {
      previewCalls.push(body as unknown as Record<string, unknown>);
      return {
        site_id: body.site_id,
        split_mode: body.split_mode,
        total_minor: 3000000,
        allocations: [
          {
            recipient_party_id: "p1",
            party_name: "علی",
            amount_minor: 1500000,
          },
          {
            recipient_party_id: "p2",
            party_name: "مریم",
            amount_minor: 1500000,
          },
        ],
      };
    };

    renderWithProviders(
      <TipsSheet
        open
        onClose={() => {}}
        sites={[{ id: "site-prev", name: "شعبه مرکزی" }]}
      />,
      { queryClient },
    );

    fireEvent.click(
      screen.getByRole("button", { name: messages.fa.tipsPayShared }),
    );
    fireEvent.click(await screen.findByLabelText("علی"));
    fireEvent.click(await screen.findByLabelText("مریم"));

    fireEvent.click(
      screen.getByRole("button", { name: messages.fa.tipsPreview }),
    );

    await waitFor(() => {
      assert.equal(previewCalls.length, 1);
      assert.equal(previewCalls[0]?.split_mode, "equal");
      assert.equal(previewCalls[0]?.total_minor, 3000000);
      assert.ok(screen.getByText(messages.fa.tipsPreviewTitle));
    });
  });
});
