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

  it("uses @manovaspace/ui Input for PIN with numeric input mode and LTR direction", () => {
    assert.ok(
      fileContent.includes('type="password"'),
      "PIN must have type password",
    );
    assert.ok(
      fileContent.includes('inputMode="numeric"'),
      "PIN must have numeric inputMode",
    );
    assert.ok(
      fileContent.includes('dir="ltr"'),
      "PIN must explicitly specify LTR direction",
    );
    assert.ok(
      fileContent.includes("maxLength={4}"),
      "PIN must have maxLength of 4",
    );
    assert.ok(
      fileContent.includes('placeholder="••••"'),
      "PIN must have placeholder ••••",
    );
  });

  it("uses @manovaspace/ui Button with correct variants for submit and quick-login", () => {
    assert.ok(
      fileContent.includes('variant="default"'),
      "Submit button must use default variant",
    );
    assert.ok(
      fileContent.includes('variant="outline"') ||
        fileContent.includes('variant="secondary"'),
      "Quick login buttons must use outline or secondary variant",
    );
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
    assert.ok(
      fileContent.includes("quickLogin"),
      "Must respect quickLogin feature flag",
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
