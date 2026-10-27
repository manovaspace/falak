import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";
import { LoginPage } from "./LoginPage";

describe("LoginPage modern component architecture", () => {
  const filePath = path.resolve(__dirname, "./LoginPage.tsx");
  const fileContent = fs.readFileSync(filePath, "utf-8");

  it("exports LoginPage as both named and default export", () => {
    assert.equal(typeof LoginPage, "function");
    assert.ok(fileContent.includes("export function LoginPage"));
    assert.ok(fileContent.includes("export default LoginPage"));
  });

  it("wraps login panel with @manovaspace/ui Card components", () => {
    assert.ok(fileContent.includes("<Card"), "Must use Card");
    assert.ok(fileContent.includes("<CardHeader"), "Must use CardHeader");
    assert.ok(fileContent.includes("<CardTitle"), "Must use CardTitle");
    assert.ok(
      fileContent.includes("<CardDescription"),
      "Must use CardDescription",
    );
    assert.ok(fileContent.includes("<CardContent"), "Must use CardContent");
  });

  it("uses MsisdnInput for phone input with bilingual locale binding", () => {
    assert.ok(
      fileContent.includes("<MsisdnInput"),
      "Must use MsisdnInput from @manovaspace/ui",
    );
    assert.ok(
      fileContent.includes('locale={locale === "fa" ? "fa-IR" : "en-US"}'),
      "Must bind locale with fa-IR or en-US",
    );
    assert.ok(
      fileContent.includes("onValueChange="),
      "Must use onValueChange callback",
    );
  });

  it("uses a password input in LTR with the current-password autocomplete hint", () => {
    assert.ok(fileContent.includes('type="password"'));
    assert.ok(fileContent.includes('autoComplete="current-password"'));
    assert.ok(fileContent.includes('dir="ltr"'));
  });

  it("has no PIN field and no quick-login shortcuts", () => {
    assert.equal(fileContent.includes("maxLength={4}"), false);
    assert.equal(
      /quickLogin|handleQuickLogin|fastLoginAs/.test(fileContent),
      false,
    );
  });

  it("uses a default-variant submit button that is disabled while submitting", () => {
    assert.ok(fileContent.includes('variant="default"'));
    assert.ok(fileContent.includes("disabled={submitting"));
  });

  it("retains brand mark, visual story block, and locale toggle", () => {
    assert.ok(
      fileContent.includes("brand--login"),
      "Must retain brand mark login class",
    );
    assert.ok(
      fileContent.includes("login-story"),
      "Must retain login-story visual block",
    );
    assert.ok(
      fileContent.includes("language-switch"),
      "Must retain language-switch locale toggle",
    );
  });

  it("contains zero raw inline style attributes or hardcoded hex colors", () => {
    assert.equal(
      /style\s*=\s*\{\{/.test(fileContent),
      false,
      "Must not contain inline styles",
    );
    assert.equal(
      /#[0-9a-fA-F]{3,8}\b/.test(fileContent),
      false,
      "Must not contain raw hex color codes",
    );
  });
});
