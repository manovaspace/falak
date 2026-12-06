import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import ProfilePage from "../features/me/ProfilePage";
import { messages } from "../lib/i18n";
import type { User } from "../lib/store";
import {
  cleanup,
  fireEvent,
  renderWithProviders,
  screen,
  within,
} from "../test/render";

const BASE_USER: User = {
  id: "u1",
  name: { fa: "", en: "" },
  phone: "+989121234567",
  role: "admin",
  active: true,
};

describe("ProfilePage name edit sheet", () => {
  afterEach(() => cleanup());

  it("renders a Name row button with accessible name, 44px height and mirrored chevron", () => {
    renderWithProviders(
      <ProfilePage
        user={BASE_USER}
        displayName="سارا احمدی"
        onSaveName={async () => {}}
      />,
    );

    const trigger = screen.getByRole("button", {
      name: `${messages.fa.name}, سارا احمدی`,
    });
    assert.ok(
      trigger.classList.contains("min-h-11") ||
        trigger.classList.contains("touch-target"),
    );

    const chevron = trigger.querySelector('[data-icon="chevron"]');
    assert.ok(chevron);
    assert.ok(
      chevron.classList.contains("rtl:-scale-x-100") ||
        chevron.classList.contains("rtl:rotate-180"),
    );
  });

  it("opens EditFieldSheet on click instead of inline editing and saves via onSaveName", async () => {
    const saved: string[] = [];
    renderWithProviders(
      <ProfilePage
        user={BASE_USER}
        displayName="سارا"
        onSaveName={async (next) => {
          saved.push(next);
        }}
      />,
    );

    assert.equal(screen.queryByRole("textbox"), null);

    fireEvent.click(
      screen.getByRole("button", { name: `${messages.fa.name}, سارا` }),
    );

    const dialog = screen.getByRole("dialog");
    assert.ok(
      within(dialog).getByRole("heading", { name: messages.fa.editName }),
    );
    const input = within(dialog).getByRole("textbox", {
      name: messages.fa.name,
    }) as HTMLInputElement;
    assert.equal(input.value, "سارا");

    fireEvent.change(input, { target: { value: "سارا کریمی" } });
    fireEvent.click(
      within(dialog).getByRole("button", { name: messages.fa.save }),
    );

    const savedMessage = await screen.findByText(messages.fa.profileNameSaved);
    assert.deepEqual(saved, ["سارا کریمی"]);
    assert.equal(
      savedMessage
        .closest('[role="status"]')
        ?.textContent?.includes(messages.fa.profileNameSaved),
      true,
    );
  });

  it("shows localized missing-name prompt and English edit/saved copy", async () => {
    renderWithProviders(
      <ProfilePage
        user={BASE_USER}
        displayName=""
        onSaveName={async () => {}}
      />,
      { locale: "en" },
    );

    const trigger = screen.getByRole("button", {
      name: `${messages.en.name}, ${messages.en.profileNameMissing}`,
    });
    fireEvent.click(trigger);

    const dialog = screen.getByRole("dialog");
    assert.ok(
      within(dialog).getByRole("heading", { name: messages.en.editName }),
    );
    const input = within(dialog).getByRole("textbox", {
      name: messages.en.name,
    });
    fireEvent.change(input, { target: { value: "Sara" } });
    fireEvent.click(
      within(dialog).getByRole("button", { name: messages.en.save }),
    );

    const savedMessage = await screen.findByText(messages.en.profileNameSaved);
    assert.equal(
      savedMessage
        .closest('[role="status"]')
        ?.textContent?.includes(messages.en.profileNameSaved),
      true,
    );
  });
});
