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
    assert.ok(shell.includes('{named ? initial : <Icon name="user"'));
  });

  it("mounts SystemVersion in AppDrawer footer", () => {
    assert.ok(drawer.includes("<SystemVersion"));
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
