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

  it("imports SystemVersion from @manovaspace/versioning", () => {
    assert.ok(
      fileContent.includes("SystemVersion") &&
        fileContent.includes("@manovaspace/versioning"),
      "Must import SystemVersion from @manovaspace/versioning",
    );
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

  it("renders logout button in NavRail footer with semantic tokens and logout icon", () => {
    assert.ok(
      fileContent.includes('<Icon name="logout"'),
      "NavRail footer must include logout icon",
    );
    assert.ok(
      fileContent.includes('t("logout")'),
      "NavRail footer must include bilingual t('logout') label",
    );
    assert.ok(
      fileContent.includes("text-destructive"),
      "Logout button must use text-destructive semantic token",
    );
    assert.ok(
      fileContent.includes("hover:bg-destructive/10"),
      "Logout button must use hover:bg-destructive/10 semantic token",
    );
    assert.ok(
      fileContent.includes("onClick={onLogout}"),
      "Logout button must attach onClick={onLogout}",
    );
  });

  it("mounts SystemVersion in NavRail footer with rail placement and packageVersion from web package.json", () => {
    assert.ok(
      fileContent.includes("<SystemVersion"),
      "Must render SystemVersion component in NavRail footer",
    );
    assert.ok(
      fileContent.includes('placement="rail"'),
      "SystemVersion must have placement='rail'",
    );
    assert.ok(
      fileContent.includes("packageVersion={webPackage.version}"),
      "SystemVersion must specify packageVersion={webPackage.version}",
    );
    assert.ok(
      fileContent.includes('locale={locale === "fa" ? "fa-IR" : "en-US"}'),
      "SystemVersion must map locale to fa-IR or en-US",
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
    assert.equal(
      fileContent.includes('t("appTagline")}'),
      false,
      "The rail brand must not show the inventory tagline under the tenant name",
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
    assert.equal(
      fileContent.includes("h-8 shrink-0"),
      false,
      "The reserved 32px row under the header was the empty band and must not return",
    );
  });

  it("switches the rail and the phone bars at lg, not md", () => {
    assert.ok(
      fileContent.includes(
        "flex min-h-screen flex-col bg-background text-foreground lg:flex-row",
      ),
      "The shell row must only split beside the rail at lg",
    );
    assert.ok(
      fileContent.includes(
        'className="md:hidden lg:flex w-62 [&_a]:min-h-11 [&_button]:min-h-11"',
      ),
      "The rail must stay hidden through tablet widths and appear at lg at 248px",
    );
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
    assert.ok(
      fileContent.includes("lg:pb-8"),
      "Content must keep dock padding until lg",
    );
    assert.equal(
      fileContent.includes("md:flex-row"),
      false,
      "The rail breakpoint must not remain at md",
    );
    assert.equal(
      fileContent.includes("md:pb-8"),
      false,
      "The content breakpoint must not remain at md",
    );
  });

  it("keeps header icon targets at least 44px at every width", () => {
    assert.ok(
      fileContent.includes("relative inline-flex size-11"),
      "The alerts icon button must be 44x44",
    );
    assert.ok(
      fileContent.includes("[&_button]:min-h-11"),
      "The version trigger must reach the 44px target",
    );
    assert.ok(
      (fileContent.match(/min-h-11/g) ?? []).length >= 2,
      "Language and logout rows must reach the 44px target",
    );
    assert.ok(
      fileContent.includes('"min-h-11 min-w-11"'),
      "The phone back button must reach the 44px target",
    );
  });

  it("uses the kit navigation, header and phone bars", () => {
    for (const component of [
      "NavRail",
      "NavTree",
      "ShellHeader",
      "Breadcrumb",
      "MobileTopBar",
    ]) {
      assert.ok(
        fileContent.includes(`${component}`),
        `AppShell must use the kit ${component}`,
      );
    }
    assert.ok(
      fileContent.includes('from "@manovaspace/ui/experimental"'),
      "MobileTopBar is an experimental kit export",
    );
    assert.ok(fileContent.includes("<MainNav"), "The phone dock is MainNav");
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
