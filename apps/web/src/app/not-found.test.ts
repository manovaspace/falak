import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

describe("Branded 404 page", () => {
  const filePath = path.resolve(__dirname, "not-found.tsx");
  const fileContent = fs.readFileSync(filePath, "utf-8");

  it("renders a single <main> landmark", () => {
    assert.equal(
      fileContent.match(/<main\b/g)?.length ?? 0,
      1,
      "not-found.tsx must contain exactly one <main>",
    );
  });

  it("shows the 404 numeral and the two actions", () => {
    for (const copy of ["۴۰۴", "بازگشت به خانه", "رفتن به تاریخچه"]) {
      assert.ok(
        fileContent.includes(copy),
        `not-found.tsx must contain "${copy}"`,
      );
    }
  });

  it("renders a single Mazandarani heading tagged as mzn", () => {
    assert.equal(
      fileContent.match(/<h1\b/g)?.length ?? 0,
      1,
      "not-found.tsx must contain exactly one <h1>",
    );
    assert.match(
      fileContent,
      /<h1\s+lang="mzn"/,
      'not-found.tsx must tag the Mazandarani <h1> with lang="mzn"',
    );
    assert.match(
      fileContent,
      /<h1\b[^>]*>\s*این بلگه پیدا نبیّه\s*<\/h1>/,
      "not-found.tsx must render the Mazandarani phrase as the <h1>",
    );
  });

  it("drops the duplicate Persian, English and hint lines", () => {
    for (const removed of [
      "این صفحه پیدا نشد",
      "Page not found",
      "Check the address and try again",
      "نشانی را بررسی کنید",
      'lang="en"',
    ]) {
      assert.ok(
        !fileContent.includes(removed),
        `not-found.tsx must not keep "${removed}"`,
      );
    }
  });

  it("links home and to the activity history", () => {
    assert.match(
      fileContent,
      /<Link href="\/">\s*بازگشت به خانه\s*<\/Link>/,
      'not-found.tsx must link "بازگشت به خانه" back to "/"',
    );
    assert.match(
      fileContent,
      /<Link href="\/inventory\/history">\s*رفتن به تاریخچه\s*<\/Link>/,
      'not-found.tsx must link "رفتن به تاریخچه" to "/inventory/history"',
    );
  });

  it("sets the Persian metadata title", () => {
    assert.ok(
      fileContent.includes('title: "صفحه پیدا نشد · فلک"'),
      "not-found.tsx must export the 404 metadata title",
    );
  });

  it("stays a server component that needs no i18n provider", () => {
    assert.ok(
      !fileContent.includes('"use client"'),
      "not-found.tsx must remain a server component",
    );
    assert.ok(
      !fileContent.includes("useI18n"),
      "not-found.tsx must not depend on the i18n provider",
    );
  });

  it("uses design tokens only, with no inline styles or hex colours", () => {
    assert.ok(
      !fileContent.includes("style={{"),
      "not-found.tsx must not use raw inline styles",
    );
    assert.ok(
      !/#[0-9a-fA-F]{3,8}\b/.test(fileContent),
      "not-found.tsx must not hardcode hex colours",
    );
  });
});
