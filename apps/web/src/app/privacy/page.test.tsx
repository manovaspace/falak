import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { render } from "@testing-library/react";
import { cleanup, screen } from "../../test/render";
import PrivacyPage, { metadata } from "./page";

describe("Privacy policy page", () => {
  afterEach(() => {
    cleanup();
  });

  it("exports Persian metadata", () => {
    assert.equal(metadata.title, "حریم خصوصی فلک");
  });

  it("renders statically without providers, with one main landmark, one h1, and the last-updated date", () => {
    const { container } = render(<PrivacyPage />);

    assert.equal(container.querySelectorAll("main").length, 1);
    assert.equal(screen.getAllByRole("heading", { level: 1 }).length, 1);
    assert.ok(screen.getByText("آخرین به‌روزرسانی: ۲ آذر ۱۴۰۵"));
  });

  it("carries all ten sections and no draft or placeholder text", () => {
    const { container } = render(<PrivacyPage />);

    for (let n = 1; n <= 10; n++) {
      assert.ok(
        document.getElementById(`privacy-${n}`),
        `section ${n} must exist`,
      );
    }

    const text = container.textContent ?? "";
    for (const removed of ["Draft", "draft", "owner review", "{{", "<TODO"]) {
      assert.equal(
        text.includes(removed),
        false,
        `page must not contain "${removed}"`,
      );
    }
  });

  it("keeps cookie names, scopes and the sub claim in Latin inside ltr code elements", () => {
    const { container } = render(<PrivacyPage />);
    const ltrCodes = Array.from(
      container.querySelectorAll('code[dir="ltr"]'),
    ).map((el) => el.textContent?.trim());

    for (const identifier of [
      "falak_refresh",
      "falak_sso",
      "openid",
      "email",
      "profile",
      "sub",
    ]) {
      assert.ok(
        ltrCodes.includes(identifier),
        `${identifier} must be rendered inside <code dir="ltr">`,
      );
    }
  });

  it("opens external links with rel=noopener and no new tab", () => {
    render(<PrivacyPage />);
    const links = screen.getAllByRole("link");
    const manovaLinks = links.filter(
      (link) => link.getAttribute("href") === "https://manova.space",
    );
    const googleLinks = links.filter(
      (link) =>
        link.getAttribute("href") ===
        "https://developers.google.com/terms/api-services-user-data-policy",
    );

    assert.equal(manovaLinks.length, 2);
    assert.equal(googleLinks.length, 1);
    for (const link of [...manovaLinks, ...googleLinks]) {
      assert.equal(link.getAttribute("rel"), "noopener");
      assert.notEqual(link.getAttribute("target"), "_blank");
    }
  });
});
