// @ts-expect-error bun:test is provided by the Bun test runner
import { mock } from "bun:test";
import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { cleanup, renderWithProviders, screen } from "../../test/render";

let currentHost: string | null = "falak.manova.space";

mock.module("next/headers", () => ({
  headers: async () =>
    new Headers(currentHost ? { host: currentHost } : undefined),
}));

const { default: FalakHomePage, metadata } = await import("./page");

describe("Workspace opener page", () => {
  afterEach(() => {
    cleanup();
    currentHost = "falak.manova.space";
  });

  it("exports the Falak metadata", () => {
    assert.equal(metadata.title, "فلک · Falak");
  });

  it("derives the suffix from the product host and falls back to the default suffix locally", async () => {
    currentHost = "falak.demo.manova.space";
    renderWithProviders(await FalakHomePage());
    assert.ok(screen.getByText(".falak.demo.manova.space"));
    cleanup();

    currentHost = "localhost:10102";
    renderWithProviders(await FalakHomePage());
    assert.ok(screen.getByText(".falak.manova.space"));
  });

  it("renders the opener form, privacy link, Persian/English copy, one main landmark and one h1", async () => {
    const { container } = renderWithProviders(await FalakHomePage());

    assert.equal(container.querySelectorAll("main").length, 1);
    const headings = screen.getAllByRole("heading", { level: 1 });
    assert.equal(headings.length, 1);
    assert.equal(headings[0]?.textContent, "فضای کاری خود را باز کنید");
    assert.ok(
      screen.getByText(
        /نشانی فضای کاری سازمان‌تان را وارد کنید\. اگر آن را نمی‌دانید، از/,
      ),
    );
    const englishLine = screen.getByText(
      /Enter your organization's workspace address\./,
    );
    assert.equal(englishLine.getAttribute("lang"), "en");
    assert.equal(englishLine.getAttribute("dir"), "ltr");

    const privacyLink = screen.getByRole("link", { name: "حریم خصوصی" });
    assert.equal(privacyLink.getAttribute("href"), "/privacy");
  });
});
