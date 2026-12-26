import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { QueryClientProvider } from "@tanstack/react-query";
import { render } from "@testing-library/react";
import { PathnameContext } from "next/dist/shared/lib/hooks-client-context.shared-runtime";
import { cleanup, makeTestQueryClient } from "../../../test/render";
import { notificationFeedKey, useRefreshFeedOnNavigation } from "../index";

function Probe({ orgId }: { orgId: string | null }) {
  useRefreshFeedOnNavigation(orgId);
  return null;
}

function tree(
  queryClient: ReturnType<typeof makeTestQueryClient>,
  pathname: string,
  orgId: string | null,
) {
  return (
    <QueryClientProvider client={queryClient}>
      <PathnameContext.Provider value={pathname}>
        <Probe orgId={orgId} />
      </PathnameContext.Provider>
    </QueryClientProvider>
  );
}

describe("useRefreshFeedOnNavigation", () => {
  afterEach(cleanup);

  it("refetches the org feed on a route change but not on the first render", () => {
    const queryClient = makeTestQueryClient();
    const invalidated: unknown[] = [];
    const original = queryClient.invalidateQueries.bind(queryClient);
    queryClient.invalidateQueries = ((filters: { queryKey?: unknown }) => {
      invalidated.push(filters.queryKey);
      return original(filters as never);
    }) as typeof queryClient.invalidateQueries;

    const view = render(tree(queryClient, "/inventory", "org-1"));
    assert.equal(invalidated.length, 0);

    view.rerender(tree(queryClient, "/finance/discrepancies", "org-1"));
    assert.deepEqual(invalidated, [notificationFeedKey("org-1")]);
  });

  it("does nothing on a route change while there is no organization", () => {
    const queryClient = makeTestQueryClient();
    let calls = 0;
    queryClient.invalidateQueries = (() => {
      calls += 1;
      return Promise.resolve();
    }) as typeof queryClient.invalidateQueries;

    const view = render(tree(queryClient, "/", null));
    view.rerender(tree(queryClient, "/inventory", null));
    assert.equal(calls, 0);
  });
});
