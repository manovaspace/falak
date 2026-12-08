import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { OpsApiError } from "@falak/core";
import { fireEvent, screen, waitFor } from "@testing-library/react";
import { messages } from "../../../lib/i18n";
import { opsApi } from "../../../shared/api";
import {
  cleanup,
  renderWithNavigation,
  seedTestSession,
} from "../../../test/render";
import { SharedTipsSheet } from "./SharedTipsSheet";

describe("SharedTipsSheet", () => {
  const origCreate = opsApi.createTipPayout.bind(opsApi);

  afterEach(() => {
    cleanup();
    opsApi.createTipPayout = origCreate;
  });

  it("splits equal pool and shows recipient result lines", async () => {
    seedTestSession(["sales.day_close.read", "sales.tips.payout"]);
    opsApi.createTipPayout = async (body) => ({
      id: "tp-1",
      site_id: body.site_id,
      pool: "shared",
      kind: "cash",
      split_mode: "equal",
      total_minor: 3000000,
      idempotency_key: body.idempotency_key,
      actor_subject: "sub-1",
      created_at: "2026-12-08T10:00:00Z",
      lines: [
        { recipient_party_id: "p1", amount_minor: 1500000 },
        { recipient_party_id: "p2", amount_minor: 1500000 },
      ],
    });

    renderWithNavigation(
      <SharedTipsSheet
        open
        onClose={() => {}}
        siteId="site-1"
        sharedMinor={3000000}
        persons={[
          { party_id: "p1", party_name: "علی", amount_minor: 0 },
          { party_id: "p2", party_name: "مریم", amount_minor: 0 },
        ]}
      />,
      { pathname: "/finance/tips" },
    );

    fireEvent.click(
      screen.getByRole("button", { name: messages.fa.tipsSubmit }),
    );
    await waitFor(() => {
      assert.ok(screen.getByText(messages.fa.tipsResultTitle));
      assert.ok(screen.getByText("علی"));
      assert.ok(screen.getByText("مریم"));
    });
  });

  it("shows no-hours refusal copy and keeps sheet open on hours split without work logs", async () => {
    seedTestSession(["sales.day_close.read", "sales.tips.payout"]);
    opsApi.createTipPayout = async () => {
      throw new OpsApiError(
        "no hours recorded",
        400,
        undefined,
        "invalid_request",
      );
    };

    renderWithNavigation(
      <SharedTipsSheet
        open
        onClose={() => {}}
        siteId="site-1"
        sharedMinor={3000000}
        persons={[{ party_id: "p1", party_name: "علی", amount_minor: 0 }]}
      />,
      { pathname: "/finance/tips" },
    );

    fireEvent.click(screen.getByText(messages.fa.tipsSplitHours));
    fireEvent.click(
      screen.getByRole("button", { name: messages.fa.tipsSubmit }),
    );
    await waitFor(() => {
      assert.ok(screen.getByText(messages.fa.tipsRefusedNoHours));
    });
  });
});
