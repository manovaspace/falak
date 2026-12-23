import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { act, render } from "@testing-library/react";
import { SearchParamsContext } from "next/dist/shared/lib/hooks-client-context.shared-runtime";
import { cleanup, fireEvent, screen } from "../../test/render";
import { useSheetUrlParam } from "./use-sheet-url-param";

function Harness({ paramName = "open" }: { paramName?: string }) {
  const [openId, setOpenId] = useSheetUrlParam(paramName);
  return (
    <div>
      <span data-testid="value">{openId ?? "none"}</span>
      <button type="button" onClick={() => setOpenId("item-1")}>
        open-1
      </button>
      <button type="button" onClick={() => setOpenId("item-2")}>
        open-2
      </button>
      <button type="button" onClick={() => setOpenId(null)}>
        close
      </button>
    </div>
  );
}

describe("useSheetUrlParam", () => {
  const origUrl = window.location.href;
  const origPushState = window.history.pushState.bind(window.history);
  const origBack = window.history.back.bind(window.history);

  afterEach(() => {
    cleanup();
    window.history.pushState = origPushState;
    window.history.back = origBack;
    window.history.replaceState(null, "", origUrl);
  });

  it("preserves initial cold deep link and filters, removes with replaceState on close", () => {
    window.history.replaceState(
      null,
      "",
      "/finance/cheques?status=pending&open=item-1",
    );

    render(
      <SearchParamsContext.Provider
        value={new URLSearchParams("status=pending&open=item-1")}
      >
        <Harness />
      </SearchParamsContext.Provider>,
    );

    assert.equal(screen.getByTestId("value").textContent, "item-1");
    let params = new URLSearchParams(window.location.search);
    assert.equal(params.get("status"), "pending");
    assert.equal(params.get("open"), "item-1");

    fireEvent.click(screen.getByRole("button", { name: "open-2" }));
    assert.equal(screen.getByTestId("value").textContent, "item-2");
    params = new URLSearchParams(window.location.search);
    assert.equal(params.get("status"), "pending");
    assert.equal(params.get("open"), "item-2");

    fireEvent.click(screen.getByRole("button", { name: "close" }));
    assert.equal(screen.getByTestId("value").textContent, "none");
    params = new URLSearchParams(window.location.search);
    assert.equal(params.get("status"), "pending");
    assert.equal(params.get("open"), null);
  });

  it("pushes a history entry on open, replaces when switching, and closes via back", () => {
    window.history.replaceState(
      null,
      "",
      "/finance/transactions?status=unpaid",
    );

    let pushCount = 0;
    let backCount = 0;
    window.history.pushState = (...args) => {
      pushCount += 1;
      origPushState(...args);
    };
    window.history.back = () => {
      backCount += 1;
      window.history.replaceState(
        null,
        "",
        "/finance/transactions?status=unpaid",
      );
      window.dispatchEvent(new PopStateEvent("popstate"));
    };

    render(
      <SearchParamsContext.Provider
        value={new URLSearchParams("status=unpaid")}
      >
        <Harness paramName="transaction" />
      </SearchParamsContext.Provider>,
    );

    fireEvent.click(screen.getByRole("button", { name: "open-1" }));
    assert.equal(pushCount, 1);
    assert.equal(screen.getByTestId("value").textContent, "item-1");
    assert.equal(
      new URLSearchParams(window.location.search).get("transaction"),
      "item-1",
    );
    assert.equal(
      new URLSearchParams(window.location.search).get("status"),
      "unpaid",
    );

    // Switching directly between open items replaces rather than pushing.
    fireEvent.click(screen.getByRole("button", { name: "open-2" }));
    assert.equal(pushCount, 1);
    assert.equal(screen.getByTestId("value").textContent, "item-2");
    assert.equal(
      new URLSearchParams(window.location.search).get("transaction"),
      "item-2",
    );

    // Closing a pushed sheet calls history.back() and updates state on popstate.
    fireEvent.click(screen.getByRole("button", { name: "close" }));
    assert.equal(backCount, 1);
    assert.equal(screen.getByTestId("value").textContent, "none");
    assert.equal(
      new URLSearchParams(window.location.search).get("transaction"),
      null,
    );
    assert.equal(
      new URLSearchParams(window.location.search).get("status"),
      "unpaid",
    );
  });

  it("responds to browser back and forward popstate events", () => {
    window.history.replaceState(null, "", "/finance/transactions");

    render(
      <SearchParamsContext.Provider value={new URLSearchParams()}>
        <Harness paramName="transaction" />
      </SearchParamsContext.Provider>,
    );

    fireEvent.click(screen.getByRole("button", { name: "open-1" }));
    assert.equal(screen.getByTestId("value").textContent, "item-1");

    act(() => {
      window.history.replaceState(null, "", "/finance/transactions");
      window.dispatchEvent(new PopStateEvent("popstate"));
    });
    assert.equal(screen.getByTestId("value").textContent, "none");

    act(() => {
      window.history.replaceState(
        null,
        "",
        "/finance/transactions?transaction=item-1",
      );
      window.dispatchEvent(new PopStateEvent("popstate"));
    });
    assert.equal(screen.getByTestId("value").textContent, "item-1");
  });

  it("closes the sheet when a soft Next.js navigation clears the query param", () => {
    window.history.replaceState(
      null,
      "",
      "/finance/transactions?transaction=item-1",
    );

    const { rerender } = render(
      <SearchParamsContext.Provider
        value={new URLSearchParams("transaction=item-1")}
      >
        <Harness paramName="transaction" />
      </SearchParamsContext.Provider>,
    );

    assert.equal(screen.getByTestId("value").textContent, "item-1");

    rerender(
      <SearchParamsContext.Provider value={new URLSearchParams()}>
        <Harness paramName="transaction" />
      </SearchParamsContext.Provider>,
    );

    assert.equal(screen.getByTestId("value").textContent, "none");
    assert.equal(
      new URLSearchParams(window.location.search).get("transaction"),
      null,
    );
  });
});
