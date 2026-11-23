import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

describe("Privacy policy page", () => {
  const fileContent = fs.readFileSync(
    path.resolve(__dirname, "page.tsx"),
    "utf-8",
  );

  it("is a static server component with no data fetching", () => {
    assert.ok(!fileContent.includes('"use client"'));
    assert.ok(!fileContent.includes("fetch("));
    assert.ok(!fileContent.includes("lib/data"));
    assert.ok(!fileContent.includes("lib/auth"));
    assert.ok(!fileContent.includes("style={"), "no raw inline styles");
  });

  it("exports Persian metadata", () => {
    assert.ok(fileContent.includes("export const metadata"));
    assert.ok(fileContent.includes('title: "حریم خصوصی فلک"'));
  });

  it("renders one main landmark and one h1", () => {
    assert.equal(fileContent.match(/<main\b/g)?.length ?? 0, 1);
    assert.equal(fileContent.match(/<h1\b/g)?.length ?? 0, 1);
  });

  it("shows the last-updated date in Persian digits", () => {
    assert.ok(fileContent.includes("آخرین به‌روزرسانی: ۲ آذر ۱۴۰۵"));
  });

  it("carries all ten sections and no draft or placeholder text", () => {
    for (let n = 1; n <= 10; n++) {
      assert.ok(
        fileContent.includes(`id="privacy-${n}"`),
        `section ${n} must exist`,
      );
    }
    for (const removed of ["Draft", "draft", "owner review", "{{", "<TODO"]) {
      assert.ok(
        !fileContent.includes(removed),
        `page must not contain "${removed}"`,
      );
    }
  });

  it("keeps cookie names, scopes and the sub claim in Latin inside ltr code", () => {
    for (const identifier of [
      "falak_refresh",
      "falak_sso",
      "openid",
      "email",
      "profile",
      "sub",
    ]) {
      const pattern = new RegExp(
        `<code dir="ltr"[^>]*>\\s*${identifier}\\s*</code>`,
      );
      assert.match(
        fileContent,
        pattern,
        `${identifier} must be a Latin code element`,
      );
    }
  });

  it("opens external links with rel=noopener and no new tab", () => {
    assert.ok(fileContent.includes('href="https://manova.space"'));
    assert.ok(fileContent.includes("href={GOOGLE_POLICY_URL}"));
    assert.ok(
      fileContent.includes(
        '"https://developers.google.com/terms/api-services-user-data-policy"',
      ),
    );
    assert.equal(fileContent.match(/rel="noopener"/g)?.length ?? 0, 3);
    assert.ok(!fileContent.includes("_blank"));
  });

  it("lives outside the authenticated route groups", () => {
    assert.ok(!__dirname.includes("(ops)"));
    assert.ok(!__dirname.includes("(auth)"));
  });
});
