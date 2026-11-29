import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

// Source-level checks: the sheets and list pages render through portals and
// client hooks, so the wiring of the add action, the FAB and the edit pen is
// asserted on the source.
function read(relPath: string) {
  return fs.readFileSync(path.resolve(__dirname, relPath), "utf-8");
}

const pages = {
  accounts: read("./FinanceAccountsPage.tsx"),
  providers: read("./ProvidersPage.tsx"),
};

const sheets = {
  accounts: read("./FinanceAccountDetailSheet.tsx"),
  providers: read("./ProviderDetailSheet.tsx"),
};

describe("finance list pages gate writes on finance.entries.write", () => {
  for (const [name, source] of Object.entries(pages)) {
    it(`${name}: the add action renders only with the permission`, () => {
      assert.match(
        source,
        /canWrite\s*=\s*permissions\.has\("finance\.entries\.write"\)/,
        "canWrite must come from finance.entries.write",
      );
      assert.match(
        source,
        /addAction=\{\s*canWrite\s*\?\s*\{/,
        "addAction must be behind canWrite",
      );
    });

    it(`${name}: the page renders no floating add button of its own`, () => {
      assert.ok(
        source.includes("<AppListPage"),
        "the list must render through AppListPage",
      );
      assert.equal(
        source.includes("FloatingActionButton"),
        false,
        "addAction supplies the header button and the floating button below lg",
      );
    });
  }
});

describe("finance detail sheets", () => {
  for (const [name, source] of Object.entries(sheets)) {
    it(`${name}: the edit pen depends on the permission and the view, not on the detail load`, () => {
      assert.match(
        source,
        /showsPartyEditPen\(view, canWrite\)/,
        "the pen must use showsPartyEditPen with the view and canWrite",
      );
      assert.ok(
        !/showsPartyEditPen\([^)]*(detail|isPending|isLoading|summary)/.test(
          source,
        ),
        "the pen must not depend on the detail query state",
      );
      assert.match(
        source,
        /disabled=\{!(account|provider)\}/,
        "the pen may be disabled only until a row or detail is known",
      );
    });

    it(`${name}: deactivation goes through the confirm, activation does not`, () => {
      assert.match(source, /<PartyStatusToggle/);
      assert.match(
        read("./PartyStatusToggle.tsx"),
        /isActive \? setConfirming\(true\) : onChange\(true\)/,
      );
    });

    it(`${name}: the footer order is cancel then save`, () => {
      assert.match(
        read("../wizards/ExpensePartyForms.tsx"),
        /PartyFormFooter[\s\S]*?cancel[\s\S]*?type="submit"/,
      );
    });
  }
});

describe("finance routes", () => {
  it("both routes wrap their page in Suspense with ListPageSkeleton", () => {
    for (const rel of [
      "../../app/(ops)/finance/accounts/page.tsx",
      "../../app/(ops)/finance/providers/page.tsx",
    ]) {
      const source = read(rel);
      assert.ok(source.includes("Suspense"), rel);
      assert.ok(source.includes("ListPageSkeleton"), rel);
    }
  });
});

describe("party save gating", () => {
  const forms = {
    accountsPage: read("./FinanceAccountsPage.tsx"),
    providersPage: read("./ProvidersPage.tsx"),
    accountSheet: read("./FinanceAccountDetailSheet.tsx"),
    providerSheet: read("./ProviderDetailSheet.tsx"),
    wizard: read("../wizards/ExpenseWizard.tsx"),
  };

  it("every party footer is disabled until the form reports it can save", () => {
    for (const [name, source] of Object.entries(forms)) {
      for (const match of source.matchAll(/disabled=\{!(\w+CanSave)/g)) {
        const flag = match[1] ?? "";
        const setter = `set${flag.charAt(0).toUpperCase()}${flag.slice(1)}`;
        assert.ok(
          source.includes(`onCanSaveChange={${setter}}`),
          `${name}: ${flag} must be fed by onCanSaveChange`,
        );
      }
    }
  });

  it("the detail sheets hold a facts skeleton while the deep-linked row is missing", () => {
    for (const source of [forms.accountSheet, forms.providerSheet]) {
      assert.match(
        source,
        /useMinimumVisible\(factsPending, MIN_SKELETON_MS\)/,
      );
      assert.match(source, /<PartyFactsSkeleton/);
    }
  });

  it("prefetch uses the shared query options, not a second queryFn", () => {
    assert.match(forms.accountsPage, /financeAccountDetailQueryOptions\(id\)/);
    assert.match(forms.providersPage, /providerDetailQueryOptions\(id\)/);
  });
});
