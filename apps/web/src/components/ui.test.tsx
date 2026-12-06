import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { afterEach, describe, it } from "node:test";
import { cleanup, renderWithProviders, screen } from "../test/render";
import { TextField } from "./ui";
import { EntityPickerSheet } from "./wizards/EntityPicker";
import { LocationSelector } from "./wizards/WizardComponents";

describe("TextField", () => {
  afterEach(() => cleanup());

  it("links the label to the input and wires error aria attributes via kit Field", () => {
    renderWithProviders(<TextField id="name" label="Name" error="Required" />);

    const input = screen.getByRole("textbox", { name: "Name" });
    assert.equal(input.id, "name");
    assert.equal(input.getAttribute("aria-invalid"), "true");
    assert.equal(input.getAttribute("aria-describedby"), "name-error");
    assert.equal(
      document.getElementById("name-error")?.textContent,
      "Required",
    );
  });

  it("generates a stable id when none is passed and clears aria-invalid", () => {
    renderWithProviders(<TextField label="Search" />);

    const input = screen.getByRole("textbox", { name: "Search" });
    assert.ok(input.id.length > 0);
    assert.equal(input.getAttribute("aria-invalid"), null);
  });

  it("places an optional leading icon in the kit Input startAddon slot", () => {
    renderWithProviders(<TextField id="search" label="Search" icon="search" />);

    const input = screen.getByRole("textbox", { name: "Search" });
    const root = input.closest('[data-slot="input-root"]');
    assert.ok(root, "expected kit Input wrapper with data-slot=input-root");

    const startAddon = root.querySelector('[data-slot="input-start-addon"]');
    assert.ok(startAddon, "expected icon inside data-slot=input-start-addon");
    assert.ok(startAddon.querySelector('[data-icon="search"]'));
    assert.ok(
      (startAddon.compareDocumentPosition(input) &
        Node.DOCUMENT_POSITION_FOLLOWING) !==
        0,
      "startAddon must precede the input element in DOM order",
    );
  });
});

describe("search fields", () => {
  afterEach(() => cleanup());

  it("renders EntityPickerSheet and LocationSelector search boxes with kit SearchInput and .search-field", () => {
    renderWithProviders(
      <EntityPickerSheet
        open
        onClose={() => {}}
        title="انتخاب طرف حساب"
        searchPlaceholder="جستجوی طرف حساب"
        query=""
        onQueryChange={() => {}}
        options={[]}
      />,
    );

    const pickerInput = screen.getByRole("searchbox");
    assert.equal(pickerInput.getAttribute("placeholder"), "جستجوی طرف حساب");
    const pickerWrapper = pickerInput.closest('[data-slot="input-root"]');
    assert.ok(pickerWrapper?.classList.contains("search-field"));

    cleanup();

    renderWithProviders(<LocationSelector value="" onChange={() => {}} />);
    const locationInput = screen.getByRole("searchbox");
    const locationWrapper = locationInput.closest('[data-slot="input-root"]');
    assert.ok(locationWrapper?.classList.contains("search-field"));
  });
});

/**
 * Happy DOM does not load `globals.css` and `check:ui` does not verify CSS
 * selector structure. The kit `SearchInput` puts the border, radius and shadow
 * on its `.search-field` wrapper and sizes the inner input to fill it; a rule
 * targeting `.search-field input` would stack a second box inside.
 */
describe("search field styles", () => {
  const css = fs.readFileSync(
    path.resolve(__dirname, "../app/globals.css"),
    "utf-8",
  );

  it("sizes the kit search wrapper, not its inner input", () => {
    assert.doesNotMatch(css, /\.search-field\s+input\b/);
    assert.match(css, /\.search-field \{[^}]*height: 4rem;/);
  });
});
