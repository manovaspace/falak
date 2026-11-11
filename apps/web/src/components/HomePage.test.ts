import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";
import { createElement, type ReactElement } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { I18nProvider } from "../lib/i18n";
import type { User } from "../lib/store";
import HomePage, { type HomePageProps } from "./HomePage";

function render(element: ReactElement) {
  return renderToStaticMarkup(createElement(I18nProvider, null, element));
}

const staffUser: User = {
  id: "u-staff",
  name: { fa: "کارمند", en: "Staff" },
  phone: "09120000001",
  role: "staff",
  active: true,
};

const supervisorUser: User = {
  id: "u-sup",
  name: { fa: "سرپرست", en: "Supervisor" },
  phone: "09120000002",
  role: "supervisor",
  active: true,
};

const adminUser: User = {
  id: "u-admin",
  name: { fa: "مدیر", en: "Admin" },
  phone: "09120000003",
  role: "admin",
  active: true,
};

describe("HomePage Component Contract & Architecture", () => {
  const componentPath = path.resolve(__dirname, "./HomePage.tsx");
  const content = fs.readFileSync(componentPath, "utf-8");

  it("exports HomePage and HomePageProps", () => {
    assert.ok(
      content.includes("export default function HomePage") ||
        content.includes("export function HomePage"),
      "Must export HomePage component",
    );
    assert.ok(
      content.includes("HomePageProps"),
      "Must export HomePageProps type",
    );

    const testProps: Partial<HomePageProps> = {
      user: staffUser,
      pending: false,
    };
    assert.equal(testProps.user?.role, "staff");
  });

  it("removes useTodayCounts, useLedgerPage and queryViewState queries", () => {
    assert.equal(
      content.includes("useTodayCounts"),
      false,
      "HomePage must not import or use useTodayCounts",
    );
    assert.equal(
      content.includes("useLedgerPage"),
      false,
      "HomePage must not import or use useLedgerPage",
    );
    assert.equal(
      content.includes("queryViewState"),
      false,
      "HomePage must not import or use queryViewState",
    );
    assert.equal(
      content.includes("RECENT_ROWS_LIMIT"),
      false,
      "HomePage must not include recent rows limit",
    );
  });

  it("contains zero raw hex colors or inline style attributes", () => {
    assert.equal(
      content.includes("style="),
      false,
      "Must not contain inline styles",
    );
    assert.equal(
      /#[0-9a-fA-F]{3,8}\b/.test(content),
      false,
      "Must not contain hardcoded hex colors",
    );
  });

  it("embeds ModuleHomeGrid with inventory manifest", () => {
    assert.ok(
      content.includes("<ModuleHomeGrid"),
      "HomePage must render ModuleHomeGrid component",
    );
    assert.ok(
      content.includes("manifest={inventory}"),
      "HomePage must pass inventory manifest to ModuleHomeGrid",
    );
  });
});

describe("HomePage Rendering & Quick Action Row", () => {
  it("renders 4 quick operations with 44px min-height touch targets", () => {
    const html = render(
      createElement(HomePage, {
        user: staffUser,
        onAction: () => {},
      }),
    );

    // Renders the 4 quick operations in the compact row
    assert.ok(html.includes("ورود کالا")); // receive
    assert.ok(html.includes("انتقال")); // transfer
    assert.ok(html.includes("مصرف")); // consume
    assert.ok(html.includes("ضایعات")); // waste

    // Enforces 44px touch targets
    assert.ok(html.includes("min-h-11 touch-target"));
  });

  it("hides the adjust action for staff role", () => {
    const html = render(
      createElement(HomePage, {
        user: staffUser,
        onAction: () => {},
      }),
    );

    assert.equal(
      html.includes("adjust-strip"),
      false,
      "Staff must not see the adjust action",
    );
  });

  it("shows the adjust action for supervisor and admin roles", () => {
    const htmlSupervisor = render(
      createElement(HomePage, {
        user: supervisorUser,
        onAction: () => {},
      }),
    );
    assert.ok(
      htmlSupervisor.includes("adjust-strip"),
      "Supervisor must see the adjust action",
    );
    assert.ok(htmlSupervisor.includes("min-h-11 touch-target"));

    const htmlAdmin = render(
      createElement(HomePage, {
        user: adminUser,
        onAction: () => {},
      }),
    );
    assert.ok(
      htmlAdmin.includes("adjust-strip"),
      "Admin must see the adjust action",
    );
  });

  it("disables action buttons and renders sr-only loading text when pending", () => {
    const htmlPending = render(
      createElement(HomePage, {
        user: supervisorUser,
        pending: true,
        onAction: () => {},
      }),
    );

    assert.ok(htmlPending.includes("disabled"));
    assert.ok(htmlPending.includes('role="status"'));
    assert.ok(htmlPending.includes("sr-only"));
  });

  it("renders ModuleHomeGrid sections beneath the quick action row", () => {
    const html = render(
      createElement(HomePage, {
        user: staffUser,
        onAction: () => {},
      }),
    );

    // History is visible to all users (permission: null)
    assert.ok(html.includes('href="/inventory/history"'));
    // Overview is filtered out by ModuleHomeGrid
    assert.equal(html.includes('href="/inventory"'), false);
  });
});
