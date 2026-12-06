import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";
import { formatNumber, formatPhone } from "./format";

describe("formatNumber", () => {
  it("formats zero in both locales", () => {
    assert.equal(formatNumber(0, "en"), "0");
    assert.equal(formatNumber(0, "fa"), "۰");
  });

  it("keeps one fraction digit and groups thousands", () => {
    assert.equal(formatNumber(1234.5, "en"), "1,234.5");
    assert.equal(formatNumber(1234.5, "fa"), "۱٬۲۳۴٫۵");
  });

  it("rounds to at most two fraction digits", () => {
    assert.equal(formatNumber(1234.567, "en"), "1,234.57");
    assert.equal(formatNumber(1234.567, "fa"), "۱٬۲۳۴٫۵۷");
  });

  it("formats negative values", () => {
    assert.equal(formatNumber(-1234.5, "en"), "-1,234.5");
    assert.equal(formatNumber(-1234.5, "fa"), "\u200e−۱٬۲۳۴٫۵");
  });
});

describe("formatPhone", () => {
  it("uses 4-3-4 spacing with Latin digits in en", () => {
    assert.equal(formatPhone("09120000001", "en"), "0912 000 0001");
  });

  it("uses 4-3-4 spacing with Persian digits in fa", () => {
    assert.equal(formatPhone("09120000001", "fa"), "۰۹۱۲ ۰۰۰ ۰۰۰۱");
  });

  it("normalizes Persian input before formatting", () => {
    assert.equal(formatPhone("۰۹۱۲۰۰۰۰۰۰۱", "en"), "0912 000 0001");
  });
});

describe("shared formatter source guard", () => {
  const sourceRoot = path.resolve(__dirname, "..");
  const definition = /function\s+formatNumber\s*\(/;

  function sourceFiles(dir: string): string[] {
    return fs.readdirSync(dir, { withFileTypes: true }).flatMap((entry) => {
      const fullPath = path.join(dir, entry.name);
      if (entry.isDirectory()) return sourceFiles(fullPath);
      if (!/\.tsx?$/.test(entry.name)) return [];
      if (/\.test\.tsx?$/.test(entry.name)) return [];
      return [fullPath];
    });
  }

  it("defines formatNumber only in shared/format.ts", () => {
    const offenders = sourceFiles(sourceRoot).filter(
      (file) =>
        path.relative(sourceRoot, file) !== path.join("shared", "format.ts") &&
        definition.test(fs.readFileSync(file, "utf-8")),
    );

    assert.deepEqual(offenders, []);
  });
});
