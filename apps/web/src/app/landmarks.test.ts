import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

/**
 * The shell owns the page's single `<main>` landmark. Only screens that replace
 * the shell may render their own: the login form, the boot/loading screen, the
 * API-unavailable screen and pending access. Anything rendered inside
 * `AppShell` must use `<section>` or `<div>` instead.
 */
const allowedMainFiles = new Set([
  "app/(ops)/layout.tsx", // StaticBootFallback, shown only while the shell loads
  "app/global-error.tsx", // root error boundary, replaces the shell on uncaught errors
  "app/falak-home/page.tsx", // workspace opener at / on the bare product host, outside the shell, no shell
  "app/not-found.tsx", // root 404, replaces the shell for unmatched routes
  "app/privacy/page.tsx", // public privacy policy on every host, outside the shell, no shell
  "app/tenant-not-found/page.tsx", // proxy 404 for an unknown tenant host, no shell
  "app/tenant-unavailable/page.tsx", // proxy 503 when the tenant lookup fails, no shell
  "components/access-blocked.tsx", // full-page organization/module rejection
  "components/AppShell.tsx", // the shell's own content landmark
  "components/auth/AuthShell.tsx", // the sign-in and invitation page column, replaces the shell
  "components/NotTenantMember.tsx", // replaces the shell on a tenant the account is not a member of
  "components/org-picker.tsx", // full-screen organization picker
  "components/PendingAccess.tsx", // replaces the shell
  "components/loading/BootScreen.tsx", // replaces the shell
  "components/loading/ServerUnavailable.tsx", // replaces the shell
]);

function walk(directory: string): string[] {
  return fs.readdirSync(directory, { withFileTypes: true }).flatMap((entry) => {
    const resolved = path.join(directory, entry.name);
    if (entry.isDirectory()) return walk(resolved);
    if (!/\.(ts|tsx)$/.test(entry.name)) return [];
    if (/\.test\.(ts|tsx)$/.test(entry.name)) return [];
    return [resolved];
  });
}

function countMain(source: string): number {
  return source.match(/<main\b/g)?.length ?? 0;
}

describe("One main landmark per shell-rendered page", () => {
  const sourceRoot = path.resolve(__dirname, "..");
  const files = walk(sourceRoot);
  const relative = (file: string) =>
    path.relative(sourceRoot, file).split(path.sep).join("/");

  it("only allows <main> in the shell and screens that replace it", () => {
    const offenders = files
      .filter((file) => countMain(fs.readFileSync(file, "utf-8")) > 0)
      .map(relative)
      .filter((file) => !allowedMainFiles.has(file));

    assert.deepEqual(
      offenders,
      [],
      `these shell-rendered files add a second <main>: ${offenders.join(", ")}`,
    );
  });

  it("keeps exactly one <main> in each allowed file", () => {
    for (const file of allowedMainFiles) {
      const source = fs.readFileSync(path.join(sourceRoot, file), "utf-8");
      assert.equal(
        countMain(source),
        1,
        `${file} must contain exactly one <main>, found ${countMain(source)}`,
      );
    }
  });

  it("never renders <main> inside a shell page component", () => {
    const shellPages = [
      "features/inventory/HomePage.tsx",
      "features/inventory/InventoryPage.tsx",
      "features/inventory/ActivityPage.tsx",
      "features/finance/expenses/ExpensesPage.tsx",
      "features/inventory/ReportsPage.tsx",
      "features/people/StaffPage.tsx",
    ];

    for (const file of shellPages) {
      const source = fs.readFileSync(path.join(sourceRoot, file), "utf-8");
      assert.equal(
        countMain(source),
        0,
        `${file} renders inside AppShell and must not add a <main>`,
      );
    }
  });
});
