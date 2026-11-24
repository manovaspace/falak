import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";
import { createElement } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { I18nProvider, messages } from "../lib/i18n";
import ListToolbar from "./ListToolbar";

describe("ListToolbar sort sheet", () => {
  const content = fs.readFileSync(
    path.resolve(__dirname, "./ListToolbar.tsx"),
    "utf-8",
  );
  const sortStart = content.indexOf('role="radiogroup"');
  const sortEnd = content.indexOf("</ResponsiveSheet>", sortStart);
  const sortList =
    sortStart >= 0 && sortEnd > sortStart
      ? content.slice(sortStart, sortEnd)
      : "";

  it("renders the sort list as a labelled radiogroup", () => {
    assert.ok(sortList.length > 0, "The sort sheet must contain a radiogroup");
    assert.ok(
      sortList.includes('role="radiogroup"'),
      "The sort list must be a radiogroup",
    );
    assert.ok(
      sortList.includes('aria-label={t("sortBy")}'),
      "The radiogroup must be labelled with the sheet title",
    );
  });

  it("marks every sort option as a radio with aria-checked", () => {
    assert.ok(sortList.includes('role="radio"'), "Sort options must be radios");
    assert.ok(
      sortList.includes("aria-checked={selected}"),
      "Sort options must expose their checked state",
    );
  });

  it("leaves no pressed-button semantics in the sort list", () => {
    assert.ok(
      !sortList.includes("aria-pressed"),
      "Sort options must not announce as pressed buttons",
    );
  });

  it("wires arrow, Home and End navigation through the shared helper", () => {
    assert.ok(content.includes("nextOptionIndex"));
    assert.ok(sortList.includes("onKeyDown={onSortKeyDown}"));
    assert.ok(content.includes("ArrowDown") && content.includes("ArrowUp"));
    assert.ok(content.includes('"Home"') && content.includes('"End"'));
  });

  it("keeps the dialog trigger and opens on the selected option", () => {
    assert.ok(content.includes('aria-haspopup="dialog"'));
    assert.ok(
      content.includes(
        "sortOptionRefs.current[index >= 0 ? index : 0]?.focus()",
      ),
      "The sheet must focus the checked option when it opens",
    );
  });
});

describe("ListToolbar filters", () => {
  const render = (
    chips: { id: string; label: string; onRemove: () => void }[],
  ) =>
    renderToStaticMarkup(
      createElement(
        I18nProvider,
        null,
        createElement(ListToolbar, {
          id: "test",
          search: { value: "", onChange: () => undefined, placeholder: "x" },
          filter: {
            activeCount: chips.length,
            onReset: () => undefined,
            fields: [],
          },
          chips,
        }),
      ),
    );

  it("renders the filter button and no inline pill row", () => {
    const html = render([]);
    assert.ok(
      html.includes(`aria-label="${messages.fa.filters}"`),
      "the filter button must be rendered",
    );
    assert.ok(!html.includes("filter-pill"), "no pill row may be rendered");
  });

  it("renders a removable chip for each active filter only", () => {
    const none = render([]);
    assert.ok(
      !none.includes(`${messages.fa.clearFilter}:`),
      "no chip may show without an active filter",
    );
    const one = render([
      { id: "status", label: "ناموجود", onRemove: () => undefined },
    ]);
    assert.ok(
      one.includes(`aria-label="${messages.fa.clearFilter}: ناموجود"`),
      "an active filter must show as a removable chip",
    );
  });
});
