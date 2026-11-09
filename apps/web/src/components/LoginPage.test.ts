import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";
import {
  DEV_QUICK_LOGIN_ACCOUNTS,
  isDevQuickLoginEnabled,
} from "../lib/dev-quick-login";
import { toE164IranMobile } from "../lib/phone";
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
    assert.ok(fileContent.includes("<h1"), "The welcome heading must be an h1");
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

  it("has no PIN field", () => {
    assert.equal(fileContent.includes("maxLength={4}"), false);
  });

  it("shows dev quick-login buttons only in development and signs in through onLogin", () => {
    assert.ok(
      fileContent.includes("isDevQuickLoginEnabled()"),
      "Must gate quick login on the development check",
    );
    assert.ok(
      fileContent.includes("DEV_QUICK_LOGIN_ACCOUNTS.map"),
      "Must render one button per dev account",
    );
    assert.ok(
      fileContent.includes("await attempt(account.mobile"),
      "Must sign in through the same attempt path as the form",
    );
    assert.equal(/quick_login|dev_login|localStorage/.test(fileContent), false);
  });

  it("only enables dev quick login in development or behind the explicit build flag", () => {
    const devLogin = fs.readFileSync(
      path.resolve(__dirname, "../lib/dev-quick-login.ts"),
      "utf-8",
    );
    assert.ok(
      devLogin.includes('process.env.NODE_ENV === "development"'),
      "Must check NODE_ENV === development",
    );
    assert.ok(
      devLogin.includes("process.env.NEXT_PUBLIC_DEV_QUICK_LOGIN"),
      "Must allow the explicit build-time opt-in",
    );
    assert.equal(/search|location\.hostname|window\./.test(devLogin), false);

    const nodeEnv = process.env.NODE_ENV;
    const flag = process.env.NEXT_PUBLIC_DEV_QUICK_LOGIN;
    // `process.env.NODE_ENV` is readonly in @types/node, so assign through the
    // index signature to exercise both runtime branches.
    const setEnv = (name: string, value: string | undefined) => {
      const env = process.env as Record<string, string | undefined>;
      if (value === undefined) delete env[name];
      else env[name] = value;
    };
    try {
      setEnv("NODE_ENV", "development");
      setEnv("NEXT_PUBLIC_DEV_QUICK_LOGIN", undefined);
      assert.equal(isDevQuickLoginEnabled(), true, "dev server shows buttons");

      setEnv("NODE_ENV", "production");
      setEnv("NEXT_PUBLIC_DEV_QUICK_LOGIN", undefined);
      assert.equal(
        isDevQuickLoginEnabled(),
        false,
        "production build hides them by default",
      );

      setEnv("NEXT_PUBLIC_DEV_QUICK_LOGIN", "1");
      assert.equal(
        isDevQuickLoginEnabled(),
        true,
        "NEXT_PUBLIC_DEV_QUICK_LOGIN=1 opts a production build in",
      );

      for (const off of ["0", "true", ""]) {
        setEnv("NEXT_PUBLIC_DEV_QUICK_LOGIN", off);
        assert.equal(
          isDevQuickLoginEnabled(),
          false,
          `only the literal "1" opts in, not ${JSON.stringify(off)}`,
        );
      }
    } finally {
      setEnv("NODE_ENV", nodeEnv);
      setEnv("NEXT_PUBLIC_DEV_QUICK_LOGIN", flag);
    }
  });

  it("uses E.164-convertible mobiles for every dev account", () => {
    for (const account of DEV_QUICK_LOGIN_ACCOUNTS) {
      assert.ok(
        toE164IranMobile(account.mobile),
        `${account.role} mobile must convert to E.164`,
      );
    }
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
