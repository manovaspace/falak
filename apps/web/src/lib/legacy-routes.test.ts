import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";
import nextConfig from "../../next.config";

type Redirect = { source: string; destination: string; permanent: boolean };

async function redirects(): Promise<Redirect[]> {
  const rules = await nextConfig.redirects?.();
  assert.ok(rules, "next.config must declare redirects()");
  return rules as Redirect[];
}

const EXPECTED: readonly [string, string][] = [
  ["/activity", "/inventory/history"],
  ["/activity/items", "/inventory/history"],
  ["/activity/:id((?!items$)[^/]+)", "/inventory/history/:id"],
  ["/inventory/history/items", "/inventory/history"],
  ["/catalog", "/inventory/catalog/items"],
  ["/catalog/:kind", "/inventory/catalog/:kind"],
  ["/receipts", "/finance/transactions"],
  ["/finance/receipts", "/finance/transactions"],
  ["/finance/expenses", "/finance/transactions"],
  ["/finance/tips", "/sales/day-closes"],
  ["/reports", "/inventory/reports"],
  ["/team", "/org/members"],
  ["/settings", "/me"],
  ["/settings/users", "/org/members"],
  ["/settings/roles", "/org/roles"],
  ["/settings/activity", "/org/audit"],
  ["/settings/brand", "/org/brand"],
  ["/profile", "/me"],
  ["/people/config", "/people/kpi"],
  ["/people/:id((?!staff$|payroll$|kpi$|config$)[^/]+)", "/people/staff/:id"],
];

describe("legacy route redirects", () => {
  it("maps every retired path to its new home", async () => {
    const rules = await redirects();
    for (const [source, destination] of EXPECTED) {
      const rule = rules.find((candidate) => candidate.source === source);
      assert.ok(rule, `missing redirect from ${source}`);
      assert.equal(rule.destination, destination, source);
    }
    assert.equal(rules.length, EXPECTED.length);
  });

  it("uses temporary redirects while the new structure settles", async () => {
    for (const rule of await redirects()) {
      assert.equal(rule.permanent, false, rule.source);
    }
  });

  it("lists the specific paths before the wildcard id patterns", async () => {
    const sources = (await redirects()).map((rule) => rule.source);
    assert.ok(
      sources.indexOf("/activity/items") <
        sources.indexOf("/activity/:id((?!items$)[^/]+)"),
    );
    assert.ok(
      sources.indexOf("/people/config") <
        sources.indexOf("/people/:id((?!staff$|payroll$|kpi$|config$)[^/]+)"),
    );
  });

  it("keeps the people section names out of the employee id pattern", async () => {
    const rule = (await redirects()).find((candidate) =>
      candidate.source.startsWith("/people/:id"),
    );
    assert.ok(rule);
    const pattern = new RegExp(
      `^/people/${rule.source.slice("/people/:id(".length, -1)}$`,
    );
    assert.equal(pattern.test("/people/staff"), false);
    assert.equal(pattern.test("/people/payroll"), false);
    assert.equal(pattern.test("/people/kpi"), false);
    assert.equal(pattern.test("/people/3f2a"), true);
  });

  it("keeps the old route folders out of the app router", () => {
    const appRoot = path.resolve(__dirname, "../app/(ops)");
    for (const retired of [
      "activity",
      "catalog",
      "receipts",
      "finance/tips",
      "reports",
      "settings",
      "profile",
      "team",
    ]) {
      assert.equal(
        fs.existsSync(path.join(appRoot, retired)),
        false,
        `app/(ops)/${retired} must be gone; its path redirects instead`,
      );
    }
  });
});
