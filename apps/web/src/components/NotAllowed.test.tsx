import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { messages } from "../lib/i18n";
import { cleanup, renderWithProviders, screen, within } from "../test/render";
import NotAllowed from "./NotAllowed";

describe("NotAllowed", () => {
  afterEach(() => cleanup());

  it("renders a heading, the hint and a link home", () => {
    renderWithProviders(<NotAllowed />);

    const alert = screen.getByRole("alert");
    const heading = within(alert).getByRole("heading", {
      level: 1,
      name: messages.fa.noAccess,
    });
    assert.ok(heading);
    assert.ok(within(alert).getByText(messages.fa.noAccessHint));

    const homeLink = within(alert).getByRole("link", {
      name: messages.fa.returnHome,
    });
    assert.equal(homeLink.getAttribute("href"), "/");
  });
});
