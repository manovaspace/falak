import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { afterEach, describe, it } from "node:test";
import { messages } from "../../lib/i18n";
import {
  cleanup,
  fireEvent,
  renderWithProviders,
  screen,
} from "../../test/render";
import { AppListPage } from "./AppListPage";

describe("AppListPage", () => {
  afterEach(() => cleanup());

  it("renders the kit list as framed with shell inset inside list-page-frame", () => {
    const { container } = renderWithProviders(
      <AppListPage
        aria-label="فهرست کالاها"
        search={{
          id: "items-search",
          placeholder: "جستجو در ۱۲ کالا",
          value: "",
          onValueChange: () => {},
        }}
        sort={{
          options: [
            { value: "newest", label: "جدیدترین" },
            { value: "name", label: "نام" },
          ],
          value: "newest",
          onValueChange: () => {},
        }}
        filters={{
          chips: [],
          sheet: {
            fields: [],
            onReset: () => {},
          },
        }}
        footer={<div>پایین صفحه</div>}
      >
        <div>ردیف آزمایشی</div>
      </AppListPage>,
    );

    assert.ok(container.querySelector(".list-page-frame"));

    const listPage = container.querySelector('[data-slot="list-page"]');
    assert.ok(listPage);
    assert.equal(listPage.getAttribute("data-variant"), "framed");
    assert.equal(listPage.getAttribute("data-inset"), "shell");

    assert.ok(screen.getByRole("textbox", { name: "جستجو در ۱۲ کالا" }));
    assert.ok(screen.getByRole("button", { name: messages.fa.filters }));
    assert.ok(
      screen.getByRole("button", { name: `${messages.fa.sortBy}: جدیدترین` }),
    );
    assert.ok(screen.getByText("ردیف آزمایشی"));
    assert.ok(screen.getByText("پایین صفحه"));
  });

  it("wires localized search clear, filter counts, chips and sheet labels", () => {
    let searchValue = "شیر";
    let removed = false;
    let clearedAll = false;

    renderWithProviders(
      <AppListPage
        aria-label="فهرست کالاها"
        search={{
          id: "items-search",
          placeholder: "جستجو",
          value: searchValue,
          onValueChange: (next) => {
            searchValue = next;
          },
        }}
        filters={{
          activeCount: 2,
          resultCount: 12,
          onClearChips: () => {
            clearedAll = true;
          },
          chips: [
            {
              id: "status",
              label: "ناموجود",
              onRemove: () => {
                removed = true;
              },
            },
            {
              id: "cat",
              label: "لبنیات",
              onRemove: () => {},
            },
          ],
          sheet: {
            fields: [],
            onReset: () => {},
          },
        }}
      >
        <div>محتوا</div>
      </AppListPage>,
    );

    fireEvent.click(
      screen.getByRole("button", { name: messages.fa.clearFilter }),
    );
    assert.equal(searchValue, "");

    assert.ok(screen.getByText("۲"));

    fireEvent.click(
      screen.getByRole("button", {
        name: `${messages.fa.clearFilter}: ناموجود`,
      }),
    );
    assert.equal(removed, true);

    fireEvent.click(
      screen.getByRole("button", { name: messages.fa.clearAllShort }),
    );
    assert.equal(clearedAll, true);

    fireEvent.click(screen.getByRole("button", { name: messages.fa.filters }));
    assert.ok(screen.getByRole("dialog"));
    assert.ok(
      screen.getByRole("button", {
        name: messages.fa.showResultsCount.replace("{count}", "۱۲"),
      }),
    );
  });

  it("keeps --list-page-gutter and --list-page-bottom-padding on .list-page-frame", () => {
    // Happy DOM does not load globals.css and check:ui (css-usage) only verifies
    // that .list-page-frame is referenced, not that it defines the custom
    // properties consumed by ListPage when inset="shell".
    const css = fs.readFileSync(
      path.resolve(__dirname, "../../app/globals.css"),
      "utf-8",
    );
    assert.ok(css.includes(".list-page-frame"));
    assert.ok(css.includes("--list-page-gutter"));
    assert.ok(css.includes("--list-page-bottom-padding"));
  });
});
