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

describe("finance accounts page gates writes on finance.accounts.manage", () => {
  it("accounts: the add action renders only with finance.accounts.manage", () => {
    assert.match(
      pages.accounts,
      /canManage\s*=\s*canManageMoneyAccounts\(permissions\)/,
      "canManage must come from finance.accounts.manage",
    );
    assert.match(
      pages.accounts,
      /addAction=\{\s*canManage\s*\?\s*\{/,
      "addAction must be behind canManage",
    );
  });

  it("accounts: the page renders no floating add button of its own", () => {
    assert.ok(
      pages.accounts.includes("<AppListPage"),
      "the list must render through AppListPage",
    );
    assert.equal(
      pages.accounts.includes("FloatingActionButton"),
      false,
      "addAction supplies the header button and the floating button below lg",
    );
  });
});

describe("providers list page gates writes on finance.entries.write", () => {
  it("providers: the add action renders only with the permission", () => {
    assert.match(
      pages.providers,
      /canWrite\s*=\s*permissions\.has\("finance\.entries\.write"\)/,
      "canWrite must come from finance.entries.write",
    );
    assert.match(
      pages.providers,
      /addAction=\{\s*canWrite\s*\?\s*\{/,
      "addAction must be behind canWrite",
    );
  });

  it("providers: the page renders no floating add button of its own", () => {
    assert.ok(
      pages.providers.includes("<AppListPage"),
      "the list must render through AppListPage",
    );
    assert.equal(
      pages.providers.includes("FloatingActionButton"),
      false,
      "addAction supplies the header button and the floating button below lg",
    );
  });
});

describe("finance detail sheets", () => {
  it("accounts: edit pen and status toggle depend on finance.accounts.manage, and identifiers mask without parties.sensitive.read", () => {
    assert.match(
      sheets.accounts,
      /canReadSensitiveAccountFields\(permissions\)/,
      "sensitive account fields must check parties.sensitive.read",
    );
    assert.match(
      sheets.accounts,
      /maskAccountIdentifier\(/,
      "identifiers must pass through maskAccountIdentifier",
    );
    assert.match(
      sheets.accounts,
      /canEditMoneyAccount\(permissions,\s*account\)/,
      "edit gating must check finance.accounts.manage + allowed_actions",
    );
    assert.match(
      sheets.accounts,
      /showsPartyEditPen\(view, canEdit\)/,
      "the pen must use showsPartyEditPen with the view and canEdit",
    );
    assert.ok(
      !/showsPartyEditPen\([^)]*(detail|isPending|isLoading|summary)/.test(
        sheets.accounts,
      ),
      "the pen must not depend on the detail query state",
    );
    assert.match(
      sheets.accounts,
      /disabled=\{!account\}/,
      "the pen may be disabled only until a row or detail is known",
    );
  });

  it("providers: the edit pen depends on the permission and the view, not on the detail load", () => {
    assert.match(
      sheets.providers,
      /showsPartyEditPen\(view, canWrite\)/,
      "the pen must use showsPartyEditPen with the view and canWrite",
    );
    assert.ok(
      !/showsPartyEditPen\([^)]*(detail|isPending|isLoading|summary)/.test(
        sheets.providers,
      ),
      "the pen must not depend on the detail query state",
    );
    assert.match(
      sheets.providers,
      /disabled=\{!provider\}/,
      "the pen may be disabled only until a row or detail is known",
    );
  });

  for (const [name, source] of Object.entries(sheets)) {
    it(`${name}: deactivation goes through the confirm, activation does not`, () => {
      assert.match(source, /<PartyStatusToggle/);
      assert.match(
        read("./PartyStatusToggle.tsx"),
        /isActive \? setConfirming\(true\) : onChange\(true\)/,
      );
    });
  }

  it("party footers put cancel before save", () => {
    assert.match(
      read("expenses/ExpensePartyForms.tsx"),
      /PartyFormFooter[\s\S]*?cancel[\s\S]*?type="submit"/,
    );
  });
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
    wizard: read("expenses/ExpenseWizardPickersSheets.tsx"),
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
    assert.match(forms.accountsPage, /moneyAccountDetailQueryOptions\(id\)/);
    assert.match(forms.providersPage, /providerDetailQueryOptions\(id\)/);
  });
});
