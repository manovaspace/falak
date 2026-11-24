import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";
import AppShell, { type AppShellProps } from "./AppShell";

describe("AppShell Component Contract", () => {
  const filePath = path.resolve(__dirname, "./AppShell.tsx");
  const fileContent = fs.readFileSync(filePath, "utf-8");

  it("exports the AppShell component", () => {
    assert.equal(typeof AppShell, "function");
  });

  it("declares onLogout optional callback in AppShellProps", () => {
    assert.ok(
      /onLogout\?:\s*\(\)\s*=>\s*void/.test(fileContent),
      "Must declare onLogout?: () => void in AppShellProps",
    );

    const testProps: Partial<AppShellProps> = {
      onLogout: () => {},
    };
    assert.equal(typeof testProps.onLogout, "function");
  });

  it("renders the in-flow notice slot before the subscription notice", () => {
    assert.ok(
      /notice\?:\s*ReactNode/.test(fileContent),
      "AppShellProps must declare an optional notice slot",
    );
    const noticeAt = fileContent.indexOf("{notice}");
    const subscriptionAt = fileContent.indexOf("<SubscriptionNotice");
    assert.ok(noticeAt > 0, "AppShell must render the notice prop");
    assert.ok(
      noticeAt < subscriptionAt,
      "The notice must render inside main, before <SubscriptionNotice",
    );
  });

  it("integrates ModuleLauncher and AppDrawer for module-centric navigation", () => {
    assert.ok(
      fileContent.includes("ModuleLauncher"),
      "Must integrate ModuleLauncher in AppShell",
    );
    assert.ok(
      fileContent.includes("AppDrawer"),
      "Must integrate AppDrawer mobile drawer in AppShell",
    );
    assert.ok(
      fileContent.includes('<Icon name="menu"'),
      "Must include hamburger menu icon trigger for AppDrawer on all mobile screens",
    );
    assert.ok(
      fileContent.includes('<Icon name="apps"'),
      "Must include apps grid icon trigger for ModuleLauncher in desktop header",
    );
  });

  it("renders the desktop ShellHeader with the tenant display name", () => {
    assert.ok(
      fileContent.includes("<ShellHeader") &&
        fileContent.includes("label={tenantName}"),
      "ShellHeader must use the tenant display name for the brand hierarchy",
    );
    assert.ok(
      fileContent.includes('tenantDisplayName(branding, t("appName"))'),
      "The tenant name must fall back to the product name",
    );
  });

  it("takes page titles from the manifests and accepts a title override", () => {
    assert.ok(
      /title\?:\s*string/.test(fileContent),
      "AppShellProps must expose an optional title override",
    );
    assert.ok(
      /resolveShellTitle\(\s*title,\s*pageOverride,\s*t\(pageLabelKey\(path\)\),?\s*\)/.test(
        fileContent,
      ),
      "Page titles must be the AppShell title, then the page claim, then the manifest label",
    );
    assert.ok(
      fileContent.includes("title={pageTitle}"),
      "ShellHeader must render the title it was given",
    );
  });

  it("shows the page title, not the module name, in the phone top bar", () => {
    assert.equal(
      fileContent.includes("t(location.module.labelKey)"),
      false,
      "The phone top bar must not show the module name in place of the page title",
    );
    const bar = fileContent.slice(fileContent.indexOf("<MobileTopBar"));
    assert.ok(
      bar.includes("{pageTitle}"),
      "The phone top bar must render the page title",
    );
    assert.ok(
      bar.includes("onWorkspaceRoot ?") && bar.includes("tenantTitle"),
      "Only the Workspace root keeps the tenant title block in the phone top bar",
    );
    assert.ok(
      bar.includes("block truncate"),
      "The phone top bar title must truncate on one line",
    );
  });

  it("reads the page claim from the shell title context", () => {
    assert.ok(
      fileContent.includes('from "../lib/shell-title"'),
      "AppShell must read the page title from lib/shell-title",
    );
  });

  it("renders a zero-height offline status region with the localized banner", () => {
    assert.ok(
      fileContent.includes("useOnline"),
      "AppShell must read connectivity from useOnline",
    );
    assert.ok(
      fileContent.includes('role="status"'),
      "The offline banner must be a status region",
    );
    assert.ok(
      fileContent.includes('t("offlineBanner")'),
      "The offline banner must use the localized copy",
    );
  });

  it("switches top bars and drawer at lg", () => {
    assert.ok(
      fileContent.includes(
        'className="sticky top-0 z-20 hidden backdrop-blur-md lg:block"',
      ),
      "The desktop page header must be hidden below lg",
    );
    assert.ok(
      fileContent.includes('className="lg:hidden"'),
      "The phone top bar must hide itself from lg up",
    );
    assert.ok(
      fileContent.includes('contentClassName="h-15"'),
      "The phone top bar must be 60px tall",
    );
    assert.ok(
      fileContent.includes(
        "pt-[calc(3.75rem+env(safe-area-inset-top,0px))] lg:pt-0",
      ),
      "Content must start below the fixed phone top bar until lg",
    );
  });

  it("keeps header icon targets at least 44px at every width", () => {
    assert.ok(
      fileContent.includes('size="icon-touch"'),
      "The alerts icon button must be 44x44",
    );
    assert.ok(
      (fileContent.match(/size="icon-touch"/g) ?? []).length >= 4,
      "The phone menu and header icon buttons must reach the 44px target",
    );
  });

  it("uses the kit navigation, header and phone bars", () => {
    for (const component of ["ShellHeader", "Breadcrumb", "MobileTopBar"]) {
      assert.ok(
        fileContent.includes(`${component}`),
        `AppShell must use the kit ${component}`,
      );
    }
    assert.ok(
      fileContent.includes('from "@manovaspace/ui/experimental"'),
      "MobileTopBar is an experimental kit export",
    );
  });

  it("uses the session modules and never calls the modules endpoint", () => {
    assert.equal(
      fileContent.includes("/api/v1/modules"),
      false,
      "The shell reads enabled modules from the session only",
    );
  });

  it("contains zero raw inline style attributes, hardcoded hex colors or Persian literals", () => {
    assert.equal(
      /style\s*=\s*\{\{/.test(fileContent),
      false,
      "Must not contain raw inline styles",
    );
    assert.equal(
      /#[0-9a-fA-F]{3,8}\b/.test(fileContent),
      false,
      "Must not contain hardcoded hex colors",
    );
    assert.equal(
      /[؀-ۿ]/.test(fileContent),
      false,
      "Shell copy belongs in lib/i18n.tsx",
    );
  });
});

describe("AppShell alert bell", () => {
  const source = fs.readFileSync(
    path.resolve(__dirname, "./AppShell.tsx"),
    "utf-8",
  );

  it("counts alerts from the server, only while balances are readable", () => {
    assert.ok(
      source.includes("useStockAlerts(store.balancesVisible)"),
      "Bell must read the server count gated on balancesVisible",
    );
    assert.equal(
      source.includes("stockAlerts("),
      false,
      "Bell must not count alerts from the preloaded store",
    );
  });

  it("shows no badge unless the alert count is ready", () => {
    assert.ok(
      source.includes('alerts.status === "ready" ? alerts.total : 0'),
      "Bell badge must stay hidden while loading or on error",
    );
  });
});
