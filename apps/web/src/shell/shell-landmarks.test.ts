import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

const read = (relative: string) =>
  fs.readFileSync(path.resolve(__dirname, relative), "utf8");

describe("shell landmarks and navigation", () => {
  const shell = read("./AppShell.tsx");
  const drawer = read("./AppDrawer.tsx");

  it("names navigation landmarks in shell and drawer", () => {
    assert.ok(
      drawer.includes(
        '<nav className="flex flex-col gap-1 p-3" aria-label={t("menu")}',
      ),
    );
    assert.ok(
      shell.includes('aria-label={t("breadcrumbNav")}'),
      "the breadcrumb trail is a named navigation landmark too",
    );
  });

  it("shows an icon for every organization entry, as module entries do", () => {
    assert.ok(drawer.includes("name={section.icon}"));
    assert.ok(drawer.includes("manifest.icon"));
  });

  it("shows the user icon, not an initial, for an account with no name", () => {
    assert.ok(
      shell.includes("named ?") &&
        shell.includes("initial") &&
        shell.includes('<Icon name="user"'),
    );
  });

  it("mounts SystemVersion in AppDrawer footer", () => {
    assert.ok(drawer.includes("<SystemVersion"));
  });
});

describe("all modules and sign-in headings", () => {
  it("leaves the all-modules heading to the shell header", () => {
    // The shell header renders the page title as the h1 at every width.
    const page = read("./AllModulesPage.tsx");
    assert.equal(page.includes("<h1"), false);
    assert.equal(page.includes("<h2"), false);
  });

  it("makes the sign-in welcome an h1", () => {
    // The shared auth shell owns the page h1; the login page passes its title in.
    const shell = read("../components/auth/AuthShell.tsx");
    assert.ok(shell.includes("<h1 className="));
    const login = read("../components/LoginPage.tsx");
    assert.ok(login.includes('t("loginTitle")'));
  });
});

describe("language settings copy", () => {
  const settings = read("../components/LanguageSettings.tsx");

  it("labels English without beta and drops the note about Persian screens", () => {
    assert.ok(settings.includes('t("languageEnglish")'));
    assert.equal(settings.includes("languageEnglishBeta"), false);
    assert.equal(settings.includes("languageHint"), false);
  });
});
