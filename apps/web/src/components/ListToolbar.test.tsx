import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { useState } from "react";
import { messages } from "../lib/i18n";
import {
  cleanup,
  fireEvent,
  renderWithProviders,
  screen,
  within,
} from "../test/render";
import ListToolbar, {
  type ListToolbarChip,
  type SortOption,
} from "./ListToolbar";

type SortKey = "newest" | "oldest" | "name";

const SORT_OPTIONS: SortOption<SortKey>[] = [
  { value: "newest", label: "جدیدترین" },
  { value: "oldest", label: "قدیمی‌ترین" },
  { value: "name", label: "نام" },
];

function ToolbarHarness({
  initialSort = "newest",
  onSortChange,
  chips = [],
  onFilterOpenChange,
  onClearChips,
}: {
  initialSort?: SortKey;
  onSortChange?: (value: SortKey) => void;
  chips?: ListToolbarChip[];
  onFilterOpenChange?: (open: boolean) => void;
  onClearChips?: () => void;
}) {
  const [sortValue, setSortValue] = useState<SortKey>(initialSort);
  const [searchValue, setSearchValue] = useState("");

  return (
    <ListToolbar
      id="test"
      search={{
        value: searchValue,
        onChange: setSearchValue,
        placeholder: "جستجو",
      }}
      sort={{
        options: SORT_OPTIONS,
        value: sortValue,
        onChange: (next) => {
          setSortValue(next);
          onSortChange?.(next);
        },
      }}
      filter={{
        activeCount: chips.length,
        onReset: () => undefined,
        fields: [],
        onOpenChange: onFilterOpenChange,
      }}
      chips={chips}
      onClearChips={onClearChips}
    />
  );
}

describe("ListToolbar sort sheet", () => {
  afterEach(() => cleanup());

  it("renders the sort trigger as a dialog opener and opens a labelled radiogroup", () => {
    renderWithProviders(<ToolbarHarness />);
    const trigger = screen.getByRole("button", { name: messages.fa.sortBy });
    assert.equal(trigger.getAttribute("aria-haspopup"), "dialog");

    fireEvent.click(trigger);
    const dialog = screen.getByRole("dialog");
    const radiogroup = within(dialog).getByRole("radiogroup", {
      name: messages.fa.sortBy,
    });
    assert.ok(radiogroup);
  });

  it("marks every sort option as a radio with aria-checked and no aria-pressed", () => {
    renderWithProviders(<ToolbarHarness initialSort="oldest" />);
    fireEvent.click(screen.getByRole("button", { name: messages.fa.sortBy }));

    const radiogroup = screen.getByRole("radiogroup", {
      name: messages.fa.sortBy,
    });
    const radios = within(radiogroup).getAllByRole("radio");
    assert.equal(radios.length, 3);

    for (const radio of radios) {
      assert.equal(radio.getAttribute("aria-pressed"), null);
    }

    assert.equal(
      within(radiogroup)
        .getByRole("radio", { name: "جدیدترین" })
        .getAttribute("aria-checked"),
      "false",
    );
    assert.equal(
      within(radiogroup)
        .getByRole("radio", { name: "قدیمی‌ترین" })
        .getAttribute("aria-checked"),
      "true",
    );
    assert.equal(
      within(radiogroup)
        .getByRole("radio", { name: "نام" })
        .getAttribute("aria-checked"),
      "false",
    );
  });

  it("opens on the currently selected option", () => {
    renderWithProviders(<ToolbarHarness initialSort="oldest" />);
    fireEvent.click(screen.getByRole("button", { name: messages.fa.sortBy }));

    const selected = screen.getByRole("radio", { name: "قدیمی‌ترین" });
    assert.ok(
      document.activeElement === selected,
      `expected activeElement to be selected radio, got ${document.activeElement?.tagName}:${document.activeElement?.textContent}`,
    );
  });

  it("opens on the first option when no option is selected", () => {
    renderWithProviders(
      <ListToolbar
        id="test"
        search={{ value: "", onChange: () => undefined, placeholder: "جستجو" }}
        sort={{
          options: SORT_OPTIONS,
          // No option matches this value, so the sheet has no checked option.
          value: "unset" as SortKey,
          onChange: () => undefined,
        }}
      />,
    );
    fireEvent.click(screen.getByRole("button", { name: messages.fa.sortBy }));

    const first = screen.getByRole("radio", { name: "جدیدترین" });
    assert.ok(
      document.activeElement === first,
      `expected activeElement to be first radio, got ${document.activeElement?.tagName}:${document.activeElement?.textContent}`,
    );
  });

  it("returns focus to the sort trigger on Escape", async () => {
    renderWithProviders(<ToolbarHarness initialSort="oldest" />);
    const trigger = screen.getByRole("button", { name: messages.fa.sortBy });
    // A keyboard or pointer user has focus on the trigger before it opens.
    trigger.focus();
    fireEvent.click(trigger);
    assert.ok(screen.getByRole("dialog"));

    fireEvent.keyDown(screen.getByRole("radio", { name: "قدیمی‌ترین" }), {
      key: "Escape",
    });
    assert.equal(screen.queryByRole("dialog"), null);
    // Radix restores focus in a timeout after the content unmounts.
    await new Promise((resolve) => setTimeout(resolve, 0));
    assert.ok(
      document.activeElement === trigger,
      `expected focus on sort trigger, got ${document.activeElement?.tagName}:${document.activeElement?.textContent}`,
    );
  });

  it("supports ArrowDown, ArrowUp, Home, End and Enter navigation", () => {
    const changes: SortKey[] = [];
    renderWithProviders(
      <ToolbarHarness
        initialSort="newest"
        onSortChange={(v) => changes.push(v)}
      />,
    );
    fireEvent.click(screen.getByRole("button", { name: messages.fa.sortBy }));

    const newest = screen.getByRole("radio", { name: "جدیدترین" });
    const oldest = screen.getByRole("radio", { name: "قدیمی‌ترین" });
    const byName = screen.getByRole("radio", { name: "نام" });

    newest.focus();
    assert.ok(document.activeElement === newest);

    fireEvent.keyDown(newest, { key: "ArrowDown" });
    assert.ok(document.activeElement === oldest);

    fireEvent.keyDown(oldest, { key: "ArrowDown" });
    assert.ok(document.activeElement === byName);

    fireEvent.keyDown(byName, { key: "ArrowDown" });
    assert.ok(document.activeElement === newest);

    fireEvent.keyDown(newest, { key: "ArrowUp" });
    assert.ok(document.activeElement === byName);

    fireEvent.keyDown(byName, { key: "Home" });
    assert.ok(document.activeElement === newest);

    fireEvent.keyDown(newest, { key: "End" });
    assert.ok(document.activeElement === byName);

    fireEvent.keyDown(byName, { key: "Enter" });
    assert.equal(screen.queryByRole("dialog"), null);
    assert.deepEqual(changes, [
      "oldest",
      "name",
      "newest",
      "name",
      "newest",
      "name",
      "name",
    ]);
  });
});

describe("ListToolbar filters", () => {
  afterEach(() => cleanup());

  it("renders the filter button and no inline pill row", () => {
    let openState = false;
    const { container } = renderWithProviders(
      <ToolbarHarness
        onFilterOpenChange={(open) => {
          openState = open;
        }}
      />,
    );

    const filterButton = screen.getByRole("button", {
      name: messages.fa.filters,
    });
    assert.equal(filterButton.getAttribute("aria-haspopup"), "dialog");
    assert.equal(container.querySelector(".filter-pill"), null);

    fireEvent.click(filterButton);
    assert.equal(openState, true);
    assert.ok(screen.getByRole("dialog"));
  });

  it("renders a removable chip for each active filter only", () => {
    renderWithProviders(<ToolbarHarness chips={[]} />);
    assert.equal(
      screen.queryByRole("button", {
        name: new RegExp(messages.fa.clearFilter),
      }),
      null,
    );

    cleanup();

    let removed = false;
    renderWithProviders(
      <ToolbarHarness
        chips={[
          {
            id: "status",
            label: "ناموجود",
            onRemove: () => {
              removed = true;
            },
          },
        ]}
      />,
    );

    const chip = screen.getByRole("button", {
      name: `${messages.fa.clearFilter}: ناموجود`,
    });
    fireEvent.click(chip);
    assert.equal(removed, true);
  });
});
