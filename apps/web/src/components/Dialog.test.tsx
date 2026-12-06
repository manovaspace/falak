import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import {
  cleanup,
  fireEvent,
  renderWithProviders,
  screen,
  within,
} from "../test/render";
import { DialogProvider, useDialog } from "./Dialog";

function ConfirmOpener({
  tone = "danger",
  onResult,
}: {
  tone?: "default" | "danger" | "warning";
  onResult?: (value: boolean) => void;
}) {
  const { confirm } = useDialog();
  return (
    <button
      type="button"
      onClick={() => {
        void confirm({
          title: "Remove the item?",
          body: "This cannot be undone.",
          cancelLabel: "Keep",
          confirmLabel: "Remove",
          tone,
        }).then((value) => {
          onResult?.(value);
        });
      }}
    >
      Open
    </button>
  );
}

function openConfirmDialog(
  options: {
    tone?: "default" | "danger" | "warning";
    onResult?: (value: boolean) => void;
  } = {},
) {
  renderWithProviders(
    <DialogProvider>
      <ConfirmOpener tone={options.tone} onResult={options.onResult} />
    </DialogProvider>,
  );
  const opener = screen.getByRole("button", { name: "Open" });
  opener.focus();
  fireEvent.click(opener);
  return { dialog: screen.getByRole("alertdialog"), opener };
}

describe("Dialog confirmation tone styling", () => {
  afterEach(() => cleanup());

  it("uses semantic destructive tokens for danger tone instead of undefined classes", () => {
    const { dialog } = openConfirmDialog({ tone: "danger" });
    const confirmButton = within(dialog).getByRole("button", {
      name: "Remove",
    });
    assert.ok(confirmButton.classList.contains("bg-destructive"));
    assert.ok(confirmButton.classList.contains("text-white"));
    assert.equal(confirmButton.classList.contains("bg-danger"), false);
  });

  it("styles danger icon container with semantic destructive tokens", () => {
    const { dialog } = openConfirmDialog({ tone: "danger" });
    const iconWrapper = dialog.querySelector(
      '[data-icon="warning"]',
    )?.parentElement;
    assert.ok(iconWrapper);
    assert.ok(iconWrapper.classList.contains("bg-destructive/10"));
    assert.ok(iconWrapper.classList.contains("text-destructive"));
  });
});

describe("Dialog confirm order", () => {
  afterEach(() => cleanup());

  it("renders cancel before the action in the footer, like sheet footers", () => {
    const { dialog } = openConfirmDialog();
    const buttons = within(dialog)
      .getAllByRole("button")
      .map((button) => button.textContent);
    assert.deepEqual(
      buttons,
      ["Keep", "Remove"],
      "cancel must come before the action in DOM order, so RTL puts cancel first",
    );
  });

  it("resolves confirm with false on cancel and true on confirm", async () => {
    const results: boolean[] = [];
    const { dialog, opener } = openConfirmDialog({
      onResult: (value) => results.push(value),
    });

    fireEvent.click(within(dialog).getByRole("button", { name: "Keep" }));
    assert.equal(screen.queryByRole("alertdialog"), null);

    fireEvent.click(opener);
    const secondDialog = screen.getByRole("alertdialog");
    fireEvent.click(
      within(secondDialog).getByRole("button", { name: "Remove" }),
    );
    assert.equal(screen.queryByRole("alertdialog"), null);

    await Promise.resolve();
    assert.deepEqual(results, [false, true]);
  });
});

describe("Dialog modal semantics and focus lifecycle", () => {
  afterEach(() => cleanup());

  it("marks the confirm dialog as modal", () => {
    const { dialog } = openConfirmDialog();
    assert.equal(
      dialog.getAttribute("aria-modal"),
      "true",
      "Confirm dialog content must set aria-modal",
    );
  });

  it("remembers focus on open and restores it when the top layer closes", async () => {
    const { dialog, opener } = openConfirmDialog();
    assert.ok(dialog.contains(document.activeElement));

    fireEvent.click(within(dialog).getByRole("button", { name: "Keep" }));
    assert.equal(screen.queryByRole("alertdialog"), null);
    await new Promise((resolve) => setTimeout(resolve, 0));
    assert.ok(
      document.activeElement === opener,
      `expected focus restored to opener, got ${document.activeElement?.tagName}`,
    );
  });

  it("gives the heading a programmatic focus target for keyboard users", () => {
    const { dialog } = openConfirmDialog();
    const heading = within(dialog).getByRole("heading", {
      name: "Remove the item?",
    });
    assert.equal(heading.getAttribute("tabindex"), "-1");
    heading.focus();
    assert.ok(document.activeElement === heading);
  });
});
