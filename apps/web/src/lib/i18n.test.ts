import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";
import { messages } from "./i18n";

declare const expect: (actual: unknown) => { toBeDefined: () => void };

/**
 * Core screens in the smoke path: login, the shell and navigation, Home,
 * Inventory list, the movement wizard, Activity with its filters, and Settings.
 */
const SMOKE_FILES = [
  "components/auth/LoginRouteScreen.tsx",
  "shell/OpsFrame.tsx",
  "app/(ops)/page.tsx",
  "features/inventory/InventoryHomeScreen.tsx",
  "features/inventory/ActivityRouteScreen.tsx",
  "shell/MeScreen.tsx",
  "components/LoginPage.tsx",
  "components/auth/login/LoginForm.tsx",
  "components/auth/login/LoginMethods.tsx",
  "components/auth/login/DemoSignIn.tsx",
  "shell/AppShell.tsx",
  "shell/ModuleNavbar.tsx",
  "shell/ModuleLauncher.tsx",
  "shell/AppDrawer.tsx",
  "components/LanguageSettings.tsx",
  "shell/AllModulesPage.tsx",
  "shell/ModuleUnavailable.tsx",
  "shell/access-blocked.tsx",
  "shell/org-picker.tsx",
  "shell/org-switch-list.tsx",
  "shell/org-workspace-switcher.tsx",
  "shell/StockAlertsSection.tsx",
  "shell/NotificationsSheet.tsx",
  "shell/NotificationBell.tsx",
  "features/inventory/HomePage.tsx",
  "features/inventory/InventoryPage.tsx",
  "features/inventory/ActivityPage.tsx",
  "features/inventory/activity/ActivityRow.tsx",
  "features/inventory/activity/use-activity-page.ts",
  "features/inventory/ActivityFilters.tsx",
  "features/inventory/ActivityOptionPager.tsx",
  "features/inventory/model/date-range-label.ts",
  "features/inventory/wizards/MovementWizard.tsx",
  "features/inventory/wizards/ItemPicker.tsx",
  "components/wizards/StepContent.tsx",
  "components/wizards/WizardComponents.tsx",
  "features/inventory/wizards/movement/SourceStep.tsx",
  "features/inventory/wizards/movement/ItemsStep.tsx",
  "features/inventory/wizards/movement/DetailsStep.tsx",
  "features/inventory/wizards/movement/ReviewStep.tsx",
] as const;

const sourceRoot = path.resolve(__dirname, "..");
const PERSIAN_LITERAL = /[\u0600-\u06FF]/;
// A language name is data, not copy: allow a bare "فارسی" literal if a screen
// ever needs to show the language in its own script.
const ALLOWED_PERSIAN_LITERALS = [/^\s*(?:"فارسی"|'فارسی'|فارسی)\s*[,;]?\s*$/];

function readSmokeFile(file: string): string {
  return fs.readFileSync(path.join(sourceRoot, file), "utf-8");
}

function stripComments(source: string): string {
  return source.replace(/\/\*[\s\S]*?\*\//g, "").replace(/\/\/[^\n]*/g, "");
}

function copyFor(locale: "fa" | "en", key: string): string | undefined {
  return (messages[locale] as unknown as Record<string, string | undefined>)[
    key
  ];
}

describe("i18n key parity", () => {
  it("defines the same keys in Persian and English", () => {
    assert.deepEqual(
      Object.keys(messages.fa).sort(),
      Object.keys(messages.en).sort(),
    );
  });

  it("has Persian and English copy for every literal key used by smoke components", () => {
    const usedKeys = new Set<string>();
    for (const file of SMOKE_FILES) {
      const source = stripComments(readSmokeFile(file));
      for (const match of source.matchAll(
        /\bt\(\s*["']([A-Za-z0-9_]+)["']\s*\)/g,
      )) {
        const key = match[1];
        if (key) usedKeys.add(key);
      }
    }

    assert.ok(usedKeys.size > 0, "no t() keys found in smoke components");
    for (const key of usedKeys) {
      assert.equal(
        typeof copyFor("fa", key),
        "string",
        `missing Persian copy for t("${key}")`,
      );
      assert.equal(
        typeof copyFor("en", key),
        "string",
        `missing English copy for t("${key}")`,
      );
    }
  });
});

describe("English smoke-path source guard", () => {
  it("contains no Persian literals outside comments and i18n files", () => {
    const offenders: string[] = [];
    for (const file of SMOKE_FILES) {
      const lines = stripComments(readSmokeFile(file)).split("\n");
      lines.forEach((line, index) => {
        if (!PERSIAN_LITERAL.test(line)) return;
        if (ALLOWED_PERSIAN_LITERALS.some((allowed) => allowed.test(line)))
          return;
        offenders.push(`${file}:${index + 1}: ${line.trim()}`);
      });
    }

    assert.deepEqual(offenders, [], offenders.join("\n"));
  });
});

describe("i18n navigation keys", () => {
  it("provides correct Persian navigation labels", () => {
    assert.equal(messages.fa.home, "خانه");
    assert.equal(messages.fa.balance, "موجودی");
    assert.equal(messages.fa.operations, "عملیات");
    assert.equal(messages.fa.adjustNav, "اصلاح");
    assert.equal(messages.fa.history, "تاریخچه");
  });

  it("provides correct English navigation labels", () => {
    assert.equal(messages.en.home, "Home");
    assert.equal(messages.en.balance, "Inventory");
    assert.equal(messages.en.stockBalance, "Balance");
    assert.equal(messages.en.operations, "Operations");
    assert.equal(messages.en.adjustNav, "Adjust");
    assert.equal(messages.en.history, "History");
  });
});

describe("Access denial copy", () => {
  it("states the denial calmly in both locales", () => {
    assert.equal(messages.fa.accessTitle, "دسترسی");
    assert.equal(messages.fa.noAccess, "به این بخش دسترسی ندارید");
    assert.equal(
      messages.fa.noAccessHint,
      "برای دسترسی، با مدیر سیستم تماس بگیرید.",
    );
    assert.equal(messages.en.accessTitle, "Access");
    assert.equal(
      messages.en.noAccess,
      "You do not have access to this section",
    );
    assert.equal(messages.en.noAccessHint, "Ask an administrator for access.");
  });
});

describe("Catalog translations", () => {
  it("provides complete action and safety translation keys in Persian and English", () => {
    const requiredKeys = [
      "edit",
      "delete",
      "deactivate",
      "activate",
      "status",
      "inactive",
      "allStatuses",
      "activeOnly",
      "inactiveOnly",
      "deactivateConfirmTitle",
      "deactivateConfirmBody",
      "deleteConfirmTitle",
      "deleteConfirmBody",
      "cannotDeleteTitle",
      "cannotDeleteItemWithTransactions",
      "cannotDeleteCategoryWithItems",
      "cannotDeleteLocationWithStock",
      "cannotDeleteReasonWithMovements",
      "itemsInCategory",
      "storedItems",
      "totalUnits",
      "skuCount",
      "storageCondition",
    ] as const;

    for (const key of requiredKeys) {
      expect(messages.fa[key]).toBeDefined();
      expect(messages.en[key]).toBeDefined();
    }
  });
});
