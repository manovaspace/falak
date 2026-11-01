import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { createElement } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import {
  type ListEmptyState,
  type ListLabels,
  ListResults,
} from "./list-results";
import type { ListStatus } from "./types";

const labels: ListLabels = {
  previous: "Previous",
  next: "Next",
  page: (page, of) => `Page ${page} of ${of}`,
  showing: (from, to, total) => `${from}-${to} of ${total}`,
  loadMore: "Load more",
};

const emptyState: ListEmptyState = {
  none: createElement("span", { "data-empty-state": "none" }, "Nothing yet"),
  noMatch: createElement(
    "span",
    { "data-empty-state": "noMatch" },
    "No results",
  ),
  pageEmpty: createElement(
    "span",
    { "data-empty-state": "pageEmpty" },
    "This page is empty",
  ),
};

function renderList(status: ListStatus, total = 0) {
  return renderToStaticMarkup(
    createElement(ListResults<string, "newest">, {
      mode: "pages",
      storageKey: "test.items",
      query: { page: 1, size: 20, q: "", filters: {}, sort: "newest" },
      total,
      status,
      items: [],
      onPageChange() {},
      onSizeChange() {},
      onLoadMore() {},
      hasMore: false,
      emptyState,
      labels,
      renderItem: (item: string) => createElement("span", null, item),
    }),
  );
}

describe("ListResults empty state", () => {
  it("wraps the empty state in one padded, centred container", () => {
    const markup = renderList("ready");
    const wrapper =
      /<div class="([^"]*)">(<span data-empty-state="none"[\s\S]*?)<\/div>/.exec(
        markup,
      );

    assert.ok(wrapper, "the empty state must render inside a wrapper element");
    const classes = (wrapper[1] ?? "").split(/\s+/);
    for (const expected of ["px-4", "py-6", "text-center"]) {
      assert.ok(
        classes.includes(expected),
        `the empty-state wrapper is missing ${expected}: ${wrapper[1]}`,
      );
    }
    assert.equal(
      /\bstyle\s*=/.test(wrapper[0]),
      false,
      "the wrapper must not use inline styles",
    );
  });

  it("never renders the empty state while loading or after a failure", () => {
    for (const status of ["loading", "error"] as const) {
      assert.doesNotMatch(
        renderList(status),
        /data-empty-state/,
        `an empty state must not render while status is ${status}`,
      );
    }
  });
});
