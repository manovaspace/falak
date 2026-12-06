import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { render } from "@testing-library/react";
import { cleanup, screen } from "../test/render";
import NotFound, { metadata } from "./not-found";

describe("Branded 404 page", () => {
  afterEach(() => {
    cleanup();
  });

  it("exports the Persian metadata title", () => {
    assert.equal(metadata.title, "صفحه پیدا نشد · فلک");
  });

  it("renders without an i18n provider, with one main landmark and a Mazandarani h1", () => {
    const { container } = render(<NotFound />);

    assert.equal(container.querySelectorAll("main").length, 1);
    assert.ok(screen.getByText("۴۰۴"));

    const headings = screen.getAllByRole("heading", { level: 1 });
    assert.equal(headings.length, 1);
    assert.equal(headings[0]?.getAttribute("lang"), "mzn");
    assert.equal(headings[0]?.textContent?.trim(), "این بلگه پیدا نبیّه");
  });

  it("drops the duplicate Persian, English and hint lines", () => {
    const { container } = render(<NotFound />);

    for (const removed of [
      "این صفحه پیدا نشد",
      "Page not found",
      "Check the address and try again",
      "نشانی را بررسی کنید",
    ]) {
      assert.equal(screen.queryByText(removed), null);
    }
    assert.equal(container.querySelector('[lang="en"]'), null);
  });

  it("links home and to the activity history", () => {
    render(<NotFound />);

    const homeLink = screen.getByRole("link", { name: "بازگشت به خانه" });
    assert.equal(homeLink.getAttribute("href"), "/");

    const historyLink = screen.getByRole("link", { name: "رفتن به تاریخچه" });
    assert.equal(historyLink.getAttribute("href"), "/inventory/history");
  });
});
