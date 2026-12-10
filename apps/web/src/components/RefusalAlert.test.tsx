import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { OpsApiError } from "@falak/core/api/client";
import { fireEvent, screen, waitFor } from "@testing-library/react";
import { opsApi } from "../shared/api";
import { cleanup, renderWithProviders } from "../test/render";
import { RefusalAlert } from "./RefusalAlert";

describe("RefusalAlert", () => {
  afterEach(cleanup);

  it("renders scope refusal, fixable_by, and submits request access", async () => {
    const origCreate = opsApi.createMyAccessRequest.bind(opsApi);
    let postedBody: unknown = null;
    opsApi.createMyAccessRequest = async (input) => {
      postedBody = input;
      return {
        id: "req-1",
        subject: "sub-1",
        permission: input.permission,
        status: "pending",
        created_at: "2026-12-08T10:00:00Z",
      };
    };

    try {
      const err = new OpsApiError(
        "scope",
        403,
        "req-1",
        "FORBIDDEN",
        undefined,
        "scope",
        "finance.entries.write",
        ["owner", "admin"],
      );
      renderWithProviders(<RefusalAlert error={err} />);

      assert.ok(screen.getByText("این دسترسی را در این مرکز ندارید."));
      assert.ok(screen.getByText(/مالک سازمان یا مدیر سازمان/));

      fireEvent.click(screen.getByRole("button", { name: "درخواست دسترسی" }));
      fireEvent.click(screen.getByRole("button", { name: "ارسال درخواست" }));

      await waitFor(() => {
        assert.ok(screen.getByText("درخواست شما برای مدیران ارسال شد."));
      });
      assert.deepEqual(postedBody, {
        permission: "finance.entries.write",
        scope: undefined,
        note: undefined,
      });
    } finally {
      opsApi.createMyAccessRequest = origCreate;
    }
  });

  it("hides Request access button for amount_limit_exceeded", () => {
    const err = new OpsApiError(
      "amount limit",
      403,
      "req-2",
      "FORBIDDEN",
      undefined,
      "amount_limit_exceeded",
      "finance.entries.write",
      ["owner"],
    );
    renderWithProviders(<RefusalAlert error={err} />);
    assert.ok(screen.getByText("مبلغ از سقف مجاز شما بیشتر است."));
    assert.equal(
      screen.queryByRole("button", { name: "درخواست دسترسی" }),
      null,
    );
  });
});
