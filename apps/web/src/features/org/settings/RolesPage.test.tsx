import assert from "node:assert/strict";
import { describe, it } from "node:test";
import type { IamRole } from "@falak/core/api/generated";
import { createElement } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { I18nProvider, messages } from "../../../lib/i18n";
import { RoleName, visibleTenantRoles } from "./RolesPage";

function role(key: string, name: string, system = true): IamRole {
  return { key, name, system, permissions: ["structure.sites.read"] };
}

describe("visibleTenantRoles", () => {
  it("hides developer while keeping all eight tenant templates and custom roles", () => {
    const all: IamRole[] = [
      role("developer", "Developer"),
      role("owner", "Owner"),
      role("admin", "Admin"),
      role("site_manager", "Site manager"),
      role("accountant", "Accountant"),
      role("cashier", "Cashier"),
      role("supervisor", "Supervisor"),
      role("staff", "Staff"),
      role("mcp_user", "MCP user"),
      role("branch_lead", "Branch lead", false),
    ];

    const visible = visibleTenantRoles(all);
    assert.deepEqual(
      visible.map((entry) => entry.key),
      [
        "owner",
        "admin",
        "site_manager",
        "accountant",
        "cashier",
        "supervisor",
        "staff",
        "mcp_user",
        "branch_lead",
      ],
    );
  });
});

describe("RoleName", () => {
  it("renders Persian labels for restaurant role templates and preserves custom names", () => {
    const html = renderToStaticMarkup(
      createElement(
        I18nProvider,
        null,
        createElement(RoleName, { role: role("site_manager", "Site manager") }),
        createElement(RoleName, { role: role("accountant", "Accountant") }),
        createElement(RoleName, { role: role("cashier", "Cashier") }),
        createElement(RoleName, { role: role("mcp_user", "MCP user") }),
        createElement(RoleName, {
          role: role("night_cashier", "صندوقدار شب", false),
        }),
      ),
    );
    assert.match(html, new RegExp(messages.fa.roleSiteManager));
    assert.match(html, new RegExp(messages.fa.roleAccountant));
    assert.match(html, new RegExp(messages.fa.roleCashier));
    assert.ok(html.includes(messages.fa.roleMcpUser));
    assert.match(html, /صندوقدار شب/);
  });

  it("provides clone and move-holders copy in fa and en", () => {
    assert.equal(messages.fa.iamRoleClone, "کپی نقش");
    assert.equal(messages.en.iamRoleClone, "Clone");
    assert.ok(messages.fa.iamRoleMoveTo.length > 0);
    assert.ok(messages.en.iamRoleMoveTo.length > 0);
  });
});
