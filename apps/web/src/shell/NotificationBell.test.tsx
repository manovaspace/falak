import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { messages } from "../lib/i18n";
import {
  cleanup,
  fireEvent,
  renderWithProviders,
  screen,
} from "../test/render";
import NotificationBell from "./NotificationBell";

function renderBell(count: number | null, onOpen = () => {}) {
  renderWithProviders(
    <NotificationBell count={count} open={false} onOpen={onOpen} />,
  );
  return screen.getByRole("button", {
    name: messages.fa.notificationBellLabel,
  });
}

describe("NotificationBell", () => {
  afterEach(cleanup);

  it("shows no badge when the count is hidden or zero", () => {
    assert.equal(renderBell(null).textContent, "");
    cleanup();
    assert.equal(renderBell(0).textContent, "");
  });

  it("shows the count with Persian digits up to 99", () => {
    assert.equal(renderBell(99).textContent, "۹۹");
  });

  it("caps the badge at 99+ above 99", () => {
    assert.equal(renderBell(100).textContent, "۹۹+");
    cleanup();
    assert.equal(renderBell(105).textContent, "۹۹+");
  });

  it("opens the sheet on tap", () => {
    let opened = false;
    const button = renderBell(3, () => {
      opened = true;
    });
    fireEvent.click(button);
    assert.ok(opened);
  });
});
