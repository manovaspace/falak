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
import ResponsiveSheet from "./Sheet";

const VARIANTS = ["modal", "drawer", "bottom", "full"] as const;

function SheetHarness({
  variant = "modal",
}: {
  variant?: (typeof VARIANTS)[number];
}) {
  const [open, setOpen] = useState(false);
  return (
    <>
      <button type="button" onClick={() => setOpen(true)}>
        Open sheet
      </button>
      <ResponsiveSheet
        variant={variant}
        title="جزئیات"
        open={open}
        onClose={() => setOpen(false)}
      >
        <button type="button">Inner action</button>
      </ResponsiveSheet>
    </>
  );
}

function FocusKeyHarness() {
  const [step, setStep] = useState("step-1");
  return (
    <ResponsiveSheet
      variant="full"
      title="مرحله"
      open={true}
      focusKey={step}
      onClose={() => {}}
    >
      <button type="button" onClick={() => setStep("step-2")}>
        Next step
      </button>
    </ResponsiveSheet>
  );
}

describe("Sheet modal semantics and focus lifecycle", () => {
  const originalScrollTo = Element.prototype.scrollTo;

  afterEach(() => {
    Element.prototype.scrollTo = originalScrollTo;
    cleanup();
  });

  it("marks every sheet variant as modal", () => {
    for (const variant of VARIANTS) {
      renderWithProviders(
        <ResponsiveSheet
          variant={variant}
          title="عنوان"
          open={true}
          onClose={() => {}}
        >
          <p>محتوا</p>
        </ResponsiveSheet>,
      );
      const dialog = screen.getByRole("dialog");
      assert.equal(dialog.getAttribute("aria-modal"), "true", variant);
      cleanup();
    }
  });

  it("remembers focus on open and restores it when the top layer closes", async () => {
    renderWithProviders(<SheetHarness variant="modal" />);
    const opener = screen.getByRole("button", { name: "Open sheet" });
    opener.focus();
    fireEvent.click(opener);

    const dialog = screen.getByRole("dialog");
    assert.ok(dialog.contains(document.activeElement));

    fireEvent.click(
      within(dialog).getByRole("button", { name: messages.fa.close }),
    );
    assert.equal(screen.queryByRole("dialog"), null);
    await new Promise((resolve) => setTimeout(resolve, 0));
    assert.ok(
      document.activeElement === opener,
      `expected focus restored to opener, got ${document.activeElement?.tagName}`,
    );
  });

  it("gives every sheet heading a programmatic focus target", () => {
    for (const variant of VARIANTS) {
      renderWithProviders(
        <ResponsiveSheet
          variant={variant}
          title="عنوان"
          open={true}
          onClose={() => {}}
        >
          <p>محتوا</p>
        </ResponsiveSheet>,
      );
      const heading = screen.getByRole("heading", { name: "عنوان" });
      assert.equal(heading.getAttribute("tabindex"), "-1", variant);
      heading.focus();
      assert.ok(document.activeElement === heading, variant);
      cleanup();
    }
  });

  it("closes on Escape and close button across variants", () => {
    for (const variant of VARIANTS) {
      let closes = 0;
      renderWithProviders(
        <ResponsiveSheet
          variant={variant}
          title="عنوان"
          open={true}
          onClose={() => {
            closes += 1;
          }}
        >
          <p>محتوا</p>
        </ResponsiveSheet>,
      );

      const dialog = screen.getByRole("dialog");
      fireEvent.keyDown(dialog, { key: "Escape" });
      fireEvent.click(
        within(dialog).getByRole("button", { name: messages.fa.close }),
      );
      assert.equal(closes, 2, variant);
      cleanup();
    }
  });

  it("slides drawer from the logical trailing edge (left in Persian, right in LTR)", () => {
    renderWithProviders(
      <ResponsiveSheet
        variant="drawer"
        title="کشو"
        open={true}
        onClose={() => {}}
      >
        <p>محتوا</p>
      </ResponsiveSheet>,
      { locale: "fa" },
    );
    const faDialog = screen.getByRole("dialog");
    assert.ok(faDialog.classList.contains("left-0"));
    assert.equal(faDialog.classList.contains("right-0"), false);

    cleanup();

    renderWithProviders(
      <ResponsiveSheet
        variant="drawer"
        title="Drawer"
        open={true}
        onClose={() => {}}
      >
        <p>Body</p>
      </ResponsiveSheet>,
      { locale: "en" },
    );
    const enDialog = screen.getByRole("dialog");
    assert.ok(enDialog.classList.contains("right-0"));
    assert.equal(enDialog.classList.contains("left-0"), false);
  });

  it("renders a back IconButton labelled with back in the full header only", () => {
    let backed = 0;
    renderWithProviders(
      <ResponsiveSheet
        variant="full"
        title="جزئیات"
        open={true}
        onClose={() => {}}
        onBack={() => {
          backed += 1;
        }}
      >
        <p>محتوا</p>
      </ResponsiveSheet>,
    );

    const backButton = screen.getByRole("button", { name: messages.fa.back });
    fireEvent.click(backButton);
    assert.equal(backed, 1);

    cleanup();

    renderWithProviders(
      <ResponsiveSheet
        variant="bottom"
        title="جزئیات"
        open={true}
        onClose={() => {}}
        onBack={() => {}}
      >
        <p>محتوا</p>
      </ResponsiveSheet>,
    );
    assert.equal(
      screen.queryByRole("button", { name: messages.fa.back }),
      null,
    );
  });

  it("moves focus and resets scroll when focusKey changes while open", () => {
    const scrollCalls: Array<ScrollToOptions | undefined> = [];
    Element.prototype.scrollTo = function (
      this: Element,
      options?: ScrollToOptions | number,
    ) {
      if (typeof options === "object") scrollCalls.push(options);
    } as typeof Element.prototype.scrollTo;

    renderWithProviders(<FocusKeyHarness />);

    const nextButton = screen.getByRole("button", { name: "Next step" });
    nextButton.focus();
    assert.ok(document.activeElement === nextButton);
    assert.equal(scrollCalls.length, 0);

    fireEvent.click(nextButton);

    const heading = screen.getByRole("heading", { name: "مرحله" });
    assert.ok(document.activeElement === heading);
    assert.deepEqual(scrollCalls, [{ top: 0 }]);
  });

  it("renders actions in the header row before the close button", () => {
    renderWithProviders(
      <ResponsiveSheet
        variant="full"
        title="جزئیات"
        open={true}
        onClose={() => {}}
        actions={<button type="button">ویرایش</button>}
      >
        <p>محتوا</p>
      </ResponsiveSheet>,
    );

    const dialog = screen.getByRole("dialog");
    const editButton = within(dialog).getByRole("button", { name: "ویرایش" });
    const closeButton = within(dialog).getByRole("button", {
      name: messages.fa.close,
    });
    assert.ok(
      (editButton.compareDocumentPosition(closeButton) &
        Node.DOCUMENT_POSITION_FOLLOWING) !==
        0,
    );
  });

  it("makes the scrollable body region keyboard-focusable when content is read-only", () => {
    renderWithProviders(
      <ResponsiveSheet
        variant="full"
        title="جزئیات حساب"
        open={true}
        onClose={() => {}}
      >
        <p>محتوای فقط خواندنی</p>
      </ResponsiveSheet>,
    );

    const dialog = screen.getByRole("dialog");
    const region = within(dialog).getByRole("region", { name: "جزئیات حساب" });
    assert.equal(region.getAttribute("tabindex"), "0");
  });
});
