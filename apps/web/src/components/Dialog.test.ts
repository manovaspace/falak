import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { afterEach, describe, it } from "node:test";
import { createElement } from "react";
import {
  cleanup,
  fireEvent,
  renderWithProviders,
  screen,
  within,
} from "../test/render";
import { DialogProvider, useDialog } from "./Dialog";

// Opens the confirm dialog the way screens do: through useDialog().confirm().
function ConfirmOpener() {
  const { confirm } = useDialog();
  return createElement(
    "button",
    {
      type: "button",
      onClick: () =>
        void confirm({
          title: "Remove the item?",
          body: "This cannot be undone.",
          cancelLabel: "Keep",
          confirmLabel: "Remove",
          tone: "danger",
        }),
    },
    "Open",
  );
}

function openConfirmDialog() {
  renderWithProviders(
    createElement(DialogProvider, null, createElement(ConfirmOpener)),
  );
  fireEvent.click(screen.getByRole("button", { name: "Open" }));
  return screen.getByRole("alertdialog");
}

describe("Dialog confirmation tone styling", () => {
  const dialogPath = path.resolve(__dirname, "./Dialog.tsx");
  const content = fs.readFileSync(dialogPath, "utf-8");

  it("uses semantic destructive tokens for danger tone instead of undefined classes", () => {
    assert.ok(
      content.includes("bg-destructive") && content.includes("text-white"),
      "Confirm button with danger tone must use bg-destructive and text-white",
    );
    assert.ok(
      !content.includes("bg-danger hover:bg-danger/90 text-white"),
      "Confirm button must not use undefined bg-danger classes",
    );
  });

  it("styles danger icon container with semantic destructive tokens", () => {
    assert.ok(
      content.includes("bg-destructive/10 text-destructive"),
      "Danger icon container must use bg-destructive/10 text-destructive",
    );
  });
});

describe("Dialog confirm order", () => {
  afterEach(cleanup);

  it("renders cancel before the action in the footer, like sheet footers", () => {
    const dialog = openConfirmDialog();
    const buttons = within(dialog)
      .getAllByRole("button")
      .map((button) => button.textContent);
    assert.deepEqual(
      buttons,
      ["Keep", "Remove"],
      "cancel must come before the action in DOM order, so RTL puts cancel first",
    );
  });
});

describe("Dialog modal semantics and focus lifecycle", () => {
  const dialogPath = path.resolve(__dirname, "./Dialog.tsx");
  const content = fs.readFileSync(dialogPath, "utf-8");

  afterEach(cleanup);

  it("marks the confirm dialog as modal", () => {
    const dialog = openConfirmDialog();
    assert.equal(
      dialog.getAttribute("aria-modal"),
      "true",
      "Confirm dialog content must set aria-modal",
    );
  });

  it("remembers focus on open and restores it when the top layer closes", () => {
    assert.ok(
      content.includes("onOpenAutoFocus"),
      "Confirm dialog must capture the previously focused element on open",
    );
    assert.ok(
      content.includes("onCloseAutoFocus"),
      "Confirm dialog must restore focus when it closes",
    );
    assert.ok(
      content.includes("restoreFocusRef") &&
        content.includes("restoreFocusRef.current = active"),
      "Confirm dialog must keep the previously focused element in a ref",
    );
    assert.ok(
      content.includes("target.focus()") &&
        content.includes("event.preventDefault()"),
      "Confirm dialog must prevent Radix falling back to body and refocus the saved element",
    );
  });

  it("gives the heading a programmatic focus target for keyboard users", () => {
    assert.ok(
      content.includes("tabIndex={-1}") &&
        content.includes("titleRef.current?.focus()"),
      "Confirm dialog heading must be focusable as a fallback",
    );
  });
});
