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

  it("shows the 404 copy in both languages", () => {
    for (const copy of [
      "۴۰۴",
      "این بلگه پیدا نبیّه",
      "این صفحه پیدا نشد",
      "Page not found",
      "بازگشت به خانه",
      "رفتن به تاریخچه",
    ]) {
      assert.ok(
        fileContent.includes(copy),
        `not-found.tsx must contain "${copy}"`,
      );
    }
  });

  it("leads with the Mazandarani heading tagged as mzn", () => {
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
    assert.ok(
      !fileContent.includes('<h1 className="text-xl'),
      "not-found.tsx must not keep the Persian copy as the <h1>",
    );
  });

  it("keeps a Persian supporting line tagged as fa", () => {
    assert.match(
      fileContent,
      /<p lang="fa"[^>]*>\s*این صفحه پیدا نشد\s*<\/p>/,
      'not-found.tsx must keep the Persian line in a lang="fa" paragraph',
    );
  });

  it("links home and to the activity history", () => {
    assert.ok(
      fileContent.includes('href="/"'),
      'not-found.tsx must link back to "/"',
    );
    assert.ok(
      fileContent.includes('href="/activity"'),
      'not-found.tsx must link to "/activity"',
    );
  });

  it("sets the Persian metadata title", () => {
    assert.ok(
      fileContent.includes('title: "صفحه پیدا نشد · فرایتو"'),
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
