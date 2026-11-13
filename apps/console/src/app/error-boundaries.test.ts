import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

describe("Error boundaries", () => {
  const consoleErrorPath = path.resolve(__dirname, "error.tsx");
  const consoleErrorContent = fs.readFileSync(consoleErrorPath, "utf-8");

  const globalErrorPath = path.resolve(__dirname, "global-error.tsx");
  const globalErrorContent = fs.readFileSync(globalErrorPath, "utf-8");

  describe("Console error boundary (error.tsx)", () => {
    it("is a client component", () => {
      assert.ok(
        consoleErrorContent.startsWith('"use client"'),
        "console error.tsx must start with 'use client'",
      );
    });

    it('renders a <div role="alert"> landmark', () => {
      assert.match(
        consoleErrorContent,
        /<div[^>]*role="alert"/,
        'console error.tsx must render <div role="alert">',
      );
    });

    it("provides retry and home recovery actions", () => {
      assert.match(
        consoleErrorContent,
        /onClick=\{\(\)\s*=>\s*reset\(\)\}/,
        "console error.tsx must invoke reset() on retry",
      );
      assert.ok(
        consoleErrorContent.includes('window.location.href = "/"'),
        "console error.tsx must provide navigation home",
      );
    });

    it("uses design tokens only with no inline styles or hardcoded hex colours", () => {
      assert.ok(
        !consoleErrorContent.includes("style={{"),
        "console error.tsx must not use inline style attributes",
      );
      assert.ok(
        !/#[0-9a-fA-F]{3,8}\b/.test(consoleErrorContent),
        "console error.tsx must not hardcode hex colours",
      );
    });
  });

  describe("Global error boundary (global-error.tsx)", () => {
    it("is a client component", () => {
      assert.ok(
        globalErrorContent.startsWith('"use client"'),
        "global-error.tsx must start with 'use client'",
      );
    });

    it("defines <html> and <body> tags for root error recovery", () => {
      assert.match(
        globalErrorContent,
        /<html\b/,
        "global-error.tsx must render <html>",
      );
      assert.match(
        globalErrorContent,
        /<body\b/,
        "global-error.tsx must render <body>",
      );
    });

    it('renders a <main role="alert"> landmark', () => {
      assert.match(
        globalErrorContent,
        /<main[^>]*role="alert"/,
        'global-error.tsx must render <main role="alert">',
      );
    });

    it("provides retry and home recovery actions", () => {
      assert.match(
        globalErrorContent,
        /onClick=\{\(\)\s*=>\s*reset\(\)\}/,
        "global-error.tsx must invoke reset() on retry",
      );
      assert.ok(
        globalErrorContent.includes('window.location.href = "/"'),
        "global-error.tsx must provide navigation home",
      );
    });

    it("uses design tokens only with no inline styles or hardcoded hex colours", () => {
      assert.ok(
        !globalErrorContent.includes("style={{"),
        "global-error.tsx must not use inline style attributes",
      );
      assert.ok(
        !/#[0-9a-fA-F]{3,8}\b/.test(globalErrorContent),
        "global-error.tsx must not hardcode hex colours",
      );
    });
  });
});
