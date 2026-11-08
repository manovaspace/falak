import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";
import AppShell, { type AppShellProps, type Page } from "./AppShell";

describe("AppShell Component Contract", () => {
  const filePath = path.resolve(__dirname, "./AppShell.tsx");
  const fileContent = fs.readFileSync(filePath, "utf-8");

  it("exports AppShell function and supports expected Page union", () => {
    assert.equal(typeof AppShell, "function");

    const samplePages: Page[] = [
      "home",
      "inventory",
      "activity",
      "receipts",
      "settings",
      "profile",
      "catalog",
      "team",
      "reports",
      "brand",
    ];

    assert.equal(samplePages.length, 10);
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

  it("passes onLogout callback to MenuSheet", () => {
    assert.ok(
      fileContent.includes("<MenuSheet") &&
        fileContent.includes("onLogout={onLogout}"),
      "Must forward onLogout prop to MenuSheet component",
    );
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

  it("renders unified ShellHeader with the tenant display name", () => {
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
      fileContent.includes('activePage === "home" ? t("appTagline")'),
      false,
      "ShellHeader must not have fragmented label override on home page",
    );
  });

  it("accepts a title override so the denial never claims the route page", () => {
    assert.ok(
      /title\?:\s*string/.test(fileContent),
      "AppShellProps must expose an optional title override",
    );
    assert.ok(
      fileContent.includes("title ??") &&
        fileContent.includes("title={pageTitle}"),
      "ShellHeader must render the override when provided",
    );
  });

  it("renders a reserved-height offline status banner", () => {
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

  it("switches the rail and bottom bar at lg, not md", () => {
    assert.ok(
      fileContent.includes("flex flex-col lg:flex-row"),
      "The shell row must only split beside the rail at lg",
    );
    assert.ok(
      fileContent.includes('className="md:hidden lg:flex"'),
      "The rail must stay hidden through tablet widths and appear at lg",
    );
    assert.ok(
      fileContent.includes('className="size-8 lg:hidden"'),
      "The header brand mark must stay visible until the rail appears",
    );
    assert.ok(
      fileContent.includes("pb-24 lg:pb-8"),
      "Content must keep bottom-bar padding until lg",
    );
    assert.ok(
      fileContent.includes('<div className="lg:hidden">'),
      "The bottom navigation must stay visible until lg",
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
      fileContent.includes('menuSheetId="app-menu"'),
      "The shell menu trigger needs the hook the 44px/tablet CSS targets",
    );
  });

  it("contains zero raw inline style attributes or hardcoded hex colors", () => {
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
  });
});
