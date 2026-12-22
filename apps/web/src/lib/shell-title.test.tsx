import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { createElement } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { PageTitle } from "../components/ui";
import {
  currentTitleClaim,
  pushTitleClaim,
  removeTitleClaim,
  resolveShellTitle,
} from "./shell-title";

describe("shell title claims", () => {
  it("has no claim, so the route label is the header title", () => {
    assert.equal(currentTitleClaim([]), null);
    assert.equal(
      resolveShellTitle(undefined, null, "Transactions"),
      "Transactions",
    );
  });

  it("lets the mounted page's claim override the route label", () => {
    const claims = pushTitleClaim([], { title: "Item A" });
    assert.equal(currentTitleClaim(claims), "Item A");
    assert.equal(resolveShellTitle(undefined, "Item A", "Inventory"), "Item A");
  });

  it("lets an explicit AppShell title override the page claim", () => {
    assert.equal(
      resolveShellTitle("Access denied", "Item A", "Inventory"),
      "Access denied",
    );
  });

  it("uses the most recent claim while several are mounted", () => {
    const outer = { title: "Outer" };
    const inner = { title: "Inner" };
    const claims = pushTitleClaim(pushTitleClaim([], outer), inner);
    assert.equal(currentTitleClaim(claims), "Inner");
  });

  it("clears the claim when its page unmounts", () => {
    const claim = { title: "Transaction" };
    const mounted = pushTitleClaim([], claim);
    assert.equal(currentTitleClaim(mounted), "Transaction");
    const unmounted = removeTitleClaim(mounted, claim);
    assert.equal(currentTitleClaim(unmounted), null);
  });

  it("restores the outer claim when the inner page unmounts", () => {
    const outer = { title: "Outer" };
    const inner = { title: "Inner" };
    const claims = removeTitleClaim(
      pushTitleClaim(pushTitleClaim([], outer), inner),
      inner,
    );
    assert.equal(currentTitleClaim(claims), "Outer");
  });

  it("removes only its own claim when two claims share the same text", () => {
    const first = { title: "Same" };
    const second = { title: "Same" };
    const claims = removeTitleClaim(
      pushTitleClaim(pushTitleClaim([], first), second),
      first,
    );
    assert.equal(claims.length, 1);
    assert.equal(claims[0], second);
  });
});

describe("PageTitle in the shell", () => {
  it("renders its subtitle and back control without an h1", () => {
    const html = renderToStaticMarkup(
      createElement(PageTitle, {
        title: "Item A",
        subtitle: "Category",
        leading: createElement("button", { type: "button" }, "Back"),
      }),
    );
    assert.equal(html.includes("<h1"), false);
    assert.match(html, /Category/);
    assert.match(html, /Back/);
  });
});
