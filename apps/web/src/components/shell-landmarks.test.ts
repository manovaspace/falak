import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

const read = (relative: string) =>
  fs.readFileSync(path.resolve(__dirname, relative), "utf8");

describe("shell landmarks and rail", () => {
  const shell = read("./AppShell.tsx");

  it("names every rail navigation landmark", () => {
    assert.ok(shell.includes('<nav aria-label={t("workspace")}'));
    assert.ok(shell.includes('<nav aria-label={t("navModules")}'));
    assert.ok(shell.includes('<nav aria-label={t("orgTitle")}'));
    assert.ok(
      shell.includes('aria-label={t("breadcrumbNav")}'),
      "the breadcrumb trail is a named navigation landmark too",
    );
  });

  it("shows an icon for every organization entry, as module entries do", () => {
    assert.ok(shell.includes("icon={section.icon}"));
    assert.ok(shell.includes("icon={manifest.icon}"));
  });

  it("shows the user icon, not an initial, for an account with no name", () => {
    assert.ok(shell.includes('{named ? initial : <Icon name="user"'));
  });

  it("names the version widget in the reader's language", () => {
    assert.ok(shell.includes("labels={systemVersionLabels(t)}"));
  });
});

describe("workspace and sign-in headings", () => {
  it("titles the workspace with an h1 at every width", () => {
    const page = read("../modules/workspace/WorkspacePage.tsx");
    assert.ok(page.includes("<h1"));
    assert.equal(page.includes("<h2"), false);
    assert.ok(
      page.includes("grid-cols-1 gap-4 p-0 md:grid-cols-2 xl:grid-cols-4"),
    );
  });

  it("makes the sign-in welcome an h1", () => {
    const login = read("./LoginPage.tsx");
    assert.ok(
      login.includes('<h1 className="text-xl font-bold tracking-tight">'),
    );
    assert.ok(login.includes('{t("loginTitle")}'));
  });
});

describe("language settings copy", () => {
  const settings = read("./LanguageSettings.tsx");

  it("labels English without beta and drops the note about Persian screens", () => {
    assert.ok(settings.includes('t("languageEnglish")'));
    assert.equal(settings.includes("languageEnglishBeta"), false);
    assert.equal(settings.includes("languageHint"), false);
  });
});
