import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { render } from "@testing-library/react";
import { SearchParamsContext } from "next/dist/shared/lib/hooks-client-context.shared-runtime";
import { cleanup, fireEvent, screen } from "../../test/render";
import { useSheetUrlParam } from "./use-sheet-url-param";

function Harness({ paramName = "open" }: { paramName?: string }) {
  const [openId, setOpenId] = useSheetUrlParam(paramName);
  return (
    <div>
      <span data-testid="value">{openId ?? "none"}</span>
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

  afterEach(() => {
    cleanup();
    window.history.replaceState(window.history.state, "", origUrl);
  });

  it("preserves initial param and filters, removes on close, and updates on open", () => {
    window.history.replaceState(
      window.history.state,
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

  it("supports a custom query parameter name", () => {
    window.history.replaceState(
      window.history.state,
      "",
      "/finance/transactions?transaction=tx-1",
    );

    render(
      <SearchParamsContext.Provider
        value={new URLSearchParams("transaction=tx-1")}
      >
        <Harness paramName="transaction" />
      </SearchParamsContext.Provider>,
    );

    assert.equal(screen.getByTestId("value").textContent, "tx-1");
    assert.equal(
      new URLSearchParams(window.location.search).get("transaction"),
      "tx-1",
    );
  });
});
