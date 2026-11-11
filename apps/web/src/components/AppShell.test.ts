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

  it("integrates ModuleSwitcher and AppDrawer for module-centric navigation", () => {
    assert.ok(
      fileContent.includes("ModuleSwitcher"),
      "Must integrate ModuleSwitcher in AppShell",
    );
    assert.ok(
      fileContent.includes("AppDrawer"),
      "Must integrate AppDrawer mobile drawer in AppShell",
    );
    assert.ok(
      fileContent.includes('<Icon name="menu"'),
      "Must include hamburger menu icon trigger for AppDrawer",
    );
    assert.ok(
      fileContent.includes("pointer-events-auto relative z-20"),
      "The mobile title wrapper must have pointer-events-auto and relative z-20 to be clickable inside MobileTopBar",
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
      fileContent.includes("title ?? t(pageLabelKey(path))"),
      "Page titles must come from the manifest labels unless overridden",
    );
    assert.ok(
      fileContent.includes("title={pageTitle}"),
      "ShellHeader must render the title it was given",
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
      fileContent.includes("relative inline-flex size-11"),
      "The alerts icon button must be 44x44",
    );
    assert.ok(
      fileContent.includes('"min-h-11 min-w-11"'),
      "The phone menu button must reach the 44px target",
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
