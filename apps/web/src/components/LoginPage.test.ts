import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";
import { LoginPage } from "./LoginPage";

function read(relativePath: string) {
  return fs.readFileSync(path.resolve(__dirname, relativePath), "utf-8");
}

const fileContent = read("./LoginPage.tsx");
const shellContent = read("./auth/AuthShell.tsx");
const motifContent = read("./auth/OrbitMotif.tsx");
const passwordFieldContent = read("./auth/PasswordField.tsx");
const googleContent = read("./auth/GoogleMark.tsx");

describe("LoginPage component architecture", () => {
  it("exports LoginPage as both named and default export", () => {
    assert.equal(typeof LoginPage, "function");
    assert.ok(fileContent.includes("export function LoginPage"));
    assert.ok(fileContent.includes("export default LoginPage"));
  });

  it("renders on the shared AuthShell with the title passed in", () => {
    assert.ok(fileContent.includes("<AuthShell"));
    assert.ok(fileContent.includes("title={title}"));
    assert.ok(shellContent.includes("<h1"), "The shell owns the page h1");
    assert.ok(shellContent.includes("text-3xl"));
    assert.ok(shellContent.includes("sm:text-4xl"));
    assert.ok(shellContent.includes("max-w-sm"));
    assert.ok(shellContent.includes("min-h-dvh"));
    assert.ok(shellContent.includes("pt-16"));
  });

  it("keeps the public props: onLogin by method, tenant, onGoogle, inviteHref", () => {
    assert.ok(
      fileContent.includes(
        "method: LoginMethod,\n    identifier: string,\n    password: string,",
      ),
    );
    assert.ok(
      fileContent.includes(
        "onGoogle?: (() => Promise<MessageKey | null>) | null;",
      ),
    );
    assert.equal(fileContent.includes("googleHref"), false);
    assert.ok(fileContent.includes('inviteHref = "/invite"'));
    assert.ok(fileContent.includes("tenant?: { name: string"));
  });

  it("lists invalid-identifier in the LoginResult union", () => {
    assert.ok(fileContent.includes('| "invalid-identifier"'));
  });

  it("renders the Google button only when onGoogle is given, as a busy button", () => {
    assert.ok(fileContent.includes("{onGoogle && ("));
    assert.ok(fileContent.includes("onClick={() => void startGoogle()}"));
    assert.ok(fileContent.includes("aria-busy={googleBusy || undefined}"));
    assert.ok(fileContent.includes("<GoogleMark"));
    assert.ok(fileContent.includes('t("signInWithGoogle")'));
  });

  it("holds the button place with a skeleton while the availability loads", () => {
    assert.ok(fileContent.includes("{googlePending && !onGoogle && ("));
    assert.ok(fileContent.includes("<Skeleton"));
  });

  it("shows a refused Google sign-in as an alert and focuses it", () => {
    assert.ok(
      fileContent.includes("const shownNotice = googleError ?? notice;"),
    );
    assert.ok(fileContent.includes("noticeRef.current?.focus()"));
    assert.ok(fileContent.includes('role="alert"'));
  });

  it("has the three method views and a view-driven form", () => {
    assert.ok(fileContent.includes('type View = "methods" | LoginMethod;'));
    assert.ok(fileContent.includes('view === "methods" ? ('));
    assert.ok(fileContent.includes("<form onSubmit={submit}"));
    assert.ok(fileContent.includes('{t("haveInvitation")}'));
    assert.ok(fileContent.includes("<Link href={inviteHref}>"));
  });

  it("remembers the method only after a successful sign-in", () => {
    assert.ok(fileContent.includes("writeLastLoginMethod(method)"));
    assert.ok(fileContent.includes("readLastLoginMethod() ??"));
    const ok = fileContent.indexOf('if (result === "ok")');
    const write = fileContent.indexOf("writeLastLoginMethod(method)");
    assert.ok(ok !== -1 && write > ok, "The write sits in the ok branch");
  });

  it("uses MsisdnInput for mobile with bilingual locale binding", () => {
    assert.ok(
      fileContent.includes("<MsisdnInput"),
      "Must use MsisdnInput from @manovaspace/ui",
    );
    assert.ok(
      fileContent.includes('locale={locale === "fa" ? "fa-IR" : "en-US"}'),
      "Must bind locale with fa-IR or en-US",
    );
    assert.ok(fileContent.includes('autoComplete="username"'));
  });

  it("uses a text input for the account identifier with the username attributes", () => {
    assert.ok(fileContent.includes('type="text"'));
    assert.ok(fileContent.includes('autoCapitalize="none"'));
    assert.ok(fileContent.includes('autoCorrect="off"'));
    assert.ok(fileContent.includes("spellCheck={false}"));
    assert.ok(fileContent.includes('name="username"'));
  });

  it("uses stable ids for the identifier and password fields", () => {
    assert.ok(fileContent.includes('id="login-identifier"'));
    assert.ok(fileContent.includes('id="login-password"'));
  });

  it("uses a password input in LTR with the current-password autocomplete hint", () => {
    assert.ok(fileContent.includes('autoComplete="current-password"'));
    assert.ok(passwordFieldContent.includes('dir="ltr"'));
    assert.ok(passwordFieldContent.includes('? "text" : "password"'));
  });

  it("has a show/hide toggle inside the password field", () => {
    assert.ok(passwordFieldContent.includes("endAddon={"));
    assert.ok(passwordFieldContent.includes('t("showPassword")'));
    assert.ok(passwordFieldContent.includes('t("hidePassword")'));
  });

  it("marks refused credentials and describes them with the error", () => {
    assert.ok(
      fileContent.includes('const passwordRefused = failure === "invalid";'),
    );
    assert.ok(
      fileContent.includes(
        "aria-describedby={passwordRefused ? ERROR_ID : undefined}",
      ),
    );
    assert.ok(
      fileContent.includes(
        "aria-describedby={identifierRefused ? ERROR_ID : undefined}",
      ),
    );
    assert.ok(fileContent.includes('role="alert"'));
  });

  it("moves focus to the field that failed after a rejected submit", () => {
    assert.ok(
      fileContent.includes(
        'if (result === "invalid-phone" || result === "invalid-identifier") {\n      identifierRef.current?.focus();',
      ),
    );
    assert.ok(
      fileContent.includes(
        '} else if (result === "invalid") {\n      passwordRef.current?.focus();',
      ),
    );
  });

  it("focuses the identifier on fine pointers only and returns focus to the method", () => {
    assert.ok(fileContent.includes('window.matchMedia("(pointer: fine)")'));
    assert.ok(
      fileContent.includes("methodButtonRefs.current[method]?.focus()"),
    );
  });

  it("disables the submit button only while submitting, never for empty fields", () => {
    assert.ok(fileContent.includes('variant="default"'));
    assert.ok(fileContent.includes("disabled={submitting}"));
    assert.equal(fileContent.includes("!identifier"), false);
    assert.equal(fileContent.includes("!password"), false);
  });

  it("keeps the unmount password clearing and the language switch", () => {
    assert.ok(fileContent.includes("useLayoutEffect"));
    assert.ok(
      fileContent.includes(
        'if (passwordRef.current) passwordRef.current.value = "";',
      ),
    );
    assert.ok(fileContent.includes('setLocale(locale === "fa" ? "en" : "fa")'));
  });

  it("drops the old story panel and its global classes", () => {
    for (const cls of [
      "login-page",
      "login-panel",
      "login-story",
      "login-decoration",
      "language-switch",
      "brand--login",
      "login-copy",
      "login-form",
    ]) {
      assert.equal(fileContent.includes(cls), false, `${cls} must be gone`);
    }
  });

  it("keeps the shell free of cards, gradients and shadows", () => {
    for (const bad of ["Card", "gradient", "shadow-", "drop-shadow"]) {
      assert.equal(
        shellContent.includes(bad),
        false,
        `AuthShell must not use ${bad}`,
      );
    }
  });

  it("draws the orbit motif as decorative, non-interactive SVG", () => {
    assert.ok(motifContent.includes('aria-hidden="true"'));
    assert.ok(motifContent.includes("pointer-events-none"));
    assert.ok(motifContent.includes("motion-reduce:animate-none"));
    assert.ok(motifContent.includes("-inset-bs-20"));
    assert.ok(motifContent.includes("lg:-inset-be-64"));
    assert.equal(
      /\bleft-|\bright-|\bml-|\bmr-/.test(motifContent),
      false,
      "logical only",
    );
  });

  it("colours the Google G through CSS variables, not hex", () => {
    for (const name of [
      "google-red",
      "google-blue",
      "google-yellow",
      "google-green",
    ]) {
      assert.ok(googleContent.includes(`fill-(--${name})`), `${name} variable`);
    }
    const css = read("../app/globals.css");
    for (const name of [
      "google-blue",
      "google-red",
      "google-yellow",
      "google-green",
    ]) {
      assert.ok(css.includes(`--${name}:`), `${name} defined in globals.css`);
    }
  });

  it("contains zero raw inline style attributes or hardcoded hex colors", () => {
    for (const source of [
      fileContent,
      passwordFieldContent,
      shellContent,
      motifContent,
      googleContent,
    ]) {
      assert.equal(
        /style\s*=\s*\{\{/.test(source),
        false,
        "Must not contain inline styles",
      );
      assert.equal(
        /#[0-9a-fA-F]{3,8}\b/.test(source),
        false,
        "Must not contain raw hex color codes",
      );
    }
  });
});

describe("LoginPage privacy link", () => {
  it("links to /privacy from the footer, next to the language switch", () => {
    assert.ok(fileContent.includes('href="/privacy"'));
    assert.ok(fileContent.includes('t("privacyPolicy")'));
    assert.ok(fileContent.includes("const footer = ("));
  });
});
