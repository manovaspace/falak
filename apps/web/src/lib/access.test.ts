import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { MODULE_REGISTRY } from "../modules/registry";
import {
  canAccess,
  canUseModule,
  moduleEnabled,
  navigationFor,
  ROUTE_RULES,
  routeModuleFor,
  routeRuleFor,
} from "./access";
import type { SessionRole } from "./auth-client";
import { canOf } from "./capabilities";

// Mirrors apps/api/internal/modules/identity/permissions.go.
const ROLE_PERMISSIONS: Record<SessionRole, readonly string[]> = {
  developer: [
    "inventory.catalog.manage",
    "inventory.catalog.read",
    "inventory.balance.read",
    "inventory.adjust",
    "inventory.write",
    "movements.read.all",
    "movements.read.own",
    "finance.entries.read",
    "finance.entries.write",
    "finance.entries.export",
    "finance.payments.record",
    "finance.categories.read",
    "finance.categories.manage",
    "finance.accounts.read",
    "parties.read",
    "users.staff.manage",
    "users.admins.manage",
    "system.manage",
    "reports.read",
    "people.manage",
    "people.payroll.read",
    "iam.roles.read",
    "iam.review.read",
    "iam.roles.manage",
    "iam.assignments.manage",
    "iam.members.invite",
    "iam.members.suspend",
    "iam.audit.read",
    "settings.branding.manage",
  ],
  owner: [
    "inventory.catalog.manage",
    "inventory.catalog.read",
    "inventory.balance.read",
    "inventory.adjust",
    "inventory.write",
    "movements.read.all",
    "movements.read.own",
    "finance.entries.read",
    "finance.entries.write",
    "finance.entries.export",
    "finance.payments.record",
    "finance.categories.read",
    "finance.categories.manage",
    "finance.accounts.read",
    "parties.read",
    "users.staff.manage",
    "users.admins.manage",
    "reports.read",
    "people.manage",
    "people.payroll.read",
    "iam.roles.read",
    "iam.review.read",
    "iam.roles.manage",
    "iam.assignments.manage",
    "iam.members.invite",
    "iam.members.suspend",
    "iam.audit.read",
    "settings.branding.manage",
  ],
  admin: [
    "inventory.catalog.manage",
    "inventory.catalog.read",
    "inventory.balance.read",
    "inventory.adjust",
    "inventory.write",
    "movements.read.all",
    "movements.read.own",
    "finance.entries.read",
    "finance.entries.write",
    "finance.entries.export",
    "finance.payments.record",
    "finance.categories.read",
    "finance.categories.manage",
    "finance.accounts.read",
    "parties.read",
    "users.staff.manage",
    "reports.read",
    "people.manage",
    "people.payroll.read",
    "iam.roles.read",
    "iam.review.read",
    "iam.roles.manage",
    "iam.assignments.manage",
    "iam.members.invite",
    "iam.members.suspend",
    "iam.audit.read",
    "settings.branding.manage",
  ],
  supervisor: [
    "inventory.catalog.read",
    "inventory.balance.read",
    "inventory.adjust",
    "inventory.write",
    "movements.read.all",
  ],
  staff: ["inventory.catalog.read", "inventory.write", "movements.read.own"],
};

const ROLES: readonly SessionRole[] = [
  "developer",
  "admin",
  "supervisor",
  "staff",
];

const permissionsFor = (role: SessionRole) => canOf(ROLE_PERMISSIONS[role]);

const ALL_MODULES = new Set(["inventory", "finance", "people"]);

type RouteExpectation = {
  path: string;
  // Listed in the same order as ROLES.
  allowed: [boolean, boolean, boolean, boolean];
};

const ROUTE_MATRIX: readonly RouteExpectation[] = [
  { path: "/", allowed: [true, true, true, true] },
  { path: "/me", allowed: [true, true, true, true] },
  { path: "/inventory", allowed: [true, true, true, true] },
  { path: "/inventory/items", allowed: [true, true, true, false] },
  { path: "/inventory/locations", allowed: [true, true, true, false] },
  { path: "/inventory/history", allowed: [true, true, true, true] },
  { path: "/inventory/catalog/items", allowed: [true, true, false, false] },
  { path: "/inventory/catalog/locations", allowed: [true, true, false, false] },
  { path: "/inventory/reports", allowed: [true, true, false, false] },
  { path: "/finance", allowed: [true, true, false, false] },
  // Transactions need finance.entries.read on the route as well as in navigation; the
  // access page is the shell's, not the transactions page's own copy.
  { path: "/finance/transactions", allowed: [true, true, false, false] },
  { path: "/finance/categories", allowed: [true, true, false, false] },
  { path: "/people", allowed: [true, true, false, false] },
  { path: "/people/staff", allowed: [true, true, false, false] },
  { path: "/people/payroll", allowed: [true, true, false, false] },
  { path: "/people/kpi", allowed: [true, true, false, false] },
  { path: "/org", allowed: [true, true, true, true] },
  { path: "/org/members", allowed: [true, true, false, false] },
  { path: "/org/mcp", allowed: [true, true, false, false] },
  { path: "/org/roles", allowed: [true, true, false, false] },
  { path: "/org/audit", allowed: [true, true, false, false] },
  { path: "/org/brand", allowed: [true, true, false, false] },
  { path: "/org/plan", allowed: [true, true, true, true] },
  { path: "/not-a-route", allowed: [true, true, true, true] },
];

describe("access manifest route matrix", () => {
  for (const route of ROUTE_MATRIX) {
    it(`matches the API matrix for ${route.path}`, () => {
      for (const [index, role] of ROLES.entries()) {
        assert.equal(
          canAccess(route.path, permissionsFor(role)),
          route.allowed[index],
          `${role} at ${route.path}`,
        );
      }
    });
  }
});

describe("access manifest prefix matching", () => {
  it("uses the longest segment-aware prefix", () => {
    assert.equal(
      routeRuleFor("/inventory/catalog/items").path,
      "/inventory/catalog",
    );
    assert.equal(
      routeRuleFor("/inventory/history/abc").path,
      "/inventory/history",
    );
    assert.equal(routeRuleFor("/inventory/").path, "/inventory");
    assert.equal(routeRuleFor("/people/staff/abc").path, "/people/staff");
    assert.equal(routeRuleFor("/org/members/").path, "/org/members");
    assert.equal(routeRuleFor("/org/audit").path, "/org/audit");
  });

  it("never matches a prefix inside another segment", () => {
    assert.equal(routeRuleFor("/teams").permission, null);
    assert.equal(routeRuleFor("/inventoryx").permission, null);
    assert.equal(routeRuleFor("/orgs").path, "");
  });

  it("normalizes query strings and trailing slashes", () => {
    assert.equal(canAccess("/inventory/items?filter=low", canOf([])), false);
    assert.equal(canAccess("/inventory/items/", canOf([])), false);
  });

  it("applies the same decision to nested routes", () => {
    const staff = permissionsFor("staff");
    const supervisor = permissionsFor("supervisor");
    assert.equal(canAccess("/inventory/locations", staff), false);
    assert.equal(canAccess("/inventory/locations", supervisor), true);
    assert.equal(canAccess("/inventory/catalog/items", supervisor), false);
    assert.equal(
      canAccess("/inventory/catalog/items", permissionsFor("admin")),
      true,
    );
    assert.equal(canAccess("/people/staff/abc", staff), false);
  });

  it("gives owner every admin permission plus admin assignment", () => {
    const owner = permissionsFor("owner");
    for (const permission of ROLE_PERMISSIONS.admin) {
      assert.equal(owner(permission), true, permission);
    }
    assert.equal(owner("users.admins.manage"), true);
  });

  it("keeps the root and unknown paths open for every role", () => {
    for (const role of ROLES) {
      assert.equal(canAccess("/", permissionsFor(role)), true);
      assert.equal(canAccess("/unknown/deep/path", permissionsFor(role)), true);
    }
  });

  it("derives a rule for every section of every manifest", () => {
    for (const manifest of MODULE_REGISTRY) {
      for (const section of manifest.sections) {
        const rule = routeRuleFor(section.path);
        assert.equal(
          rule.permission,
          section.permission,
          `${section.path} must carry its section permission`,
        );
      }
    }
    assert.ok(ROUTE_RULES.some((rule) => rule.path === "/me"));
  });
});

describe("access manifest navigation", () => {
  it("lists product modules in catalog order and the organization area last", () => {
    const nav = navigationFor(permissionsFor("admin"), ALL_MODULES);
    assert.deepEqual(
      nav.modules.map((group) => group.manifest.key),
      ["inventory", "finance", "people"],
    );
    assert.deepEqual(
      nav.organization?.sections.map((section) => section.key),
      [
        "overview",
        "members",
        "mcp",
        "parties",
        "roles",
        "accessReview",
        "audit",
        "brand",
        "plan",
      ],
    );
  });

  it("returns the expected sections for staff, supervisor and admin", () => {
    const sectionKeys = (role: SessionRole) => {
      const nav = navigationFor(permissionsFor(role), ALL_MODULES);
      return {
        modules: nav.modules.map((group) => [
          group.manifest.key,
          group.sections.map((section) => section.key),
        ]),
        organization:
          nav.organization?.sections.map((section) => section.key) ?? [],
      };
    };

    assert.deepEqual(sectionKeys("staff"), {
      modules: [["inventory", ["overview", "history"]]],
      organization: ["overview", "plan"],
    });
    assert.deepEqual(sectionKeys("supervisor"), {
      modules: [["inventory", ["overview", "items", "locations", "history"]]],
      organization: ["overview", "plan"],
    });
    assert.deepEqual(sectionKeys("admin"), {
      modules: [
        [
          "inventory",
          ["overview", "items", "locations", "history", "catalog", "reports"],
        ],
        [
          "finance",
          [
            "overview",
            "transactions",
            "accounts",
            "providers",
            "categories",
            "payments",
            "currentAccounts",
            "reports",
          ],
        ],
        ["people", ["overview", "staff", "payroll", "kpi"]],
      ],
      organization: [
        "overview",
        "members",
        "mcp",
        "parties",
        "roles",
        "accessReview",
        "audit",
        "brand",
        "plan",
      ],
    });
  });

  it("hides transactions from roles the transactions page denies", () => {
    for (const role of ["supervisor", "staff"] as const) {
      const finance = navigationFor(
        permissionsFor(role),
        ALL_MODULES,
      ).modules.find((group) => group.manifest.key === "finance");
      assert.equal(finance, undefined, `${role} must not see finance`);
    }
    for (const role of ["developer", "admin"] as const) {
      const finance = navigationFor(
        permissionsFor(role),
        ALL_MODULES,
      ).modules.find((group) => group.manifest.key === "finance");
      assert.equal(
        finance?.sections.some((section) => section.key === "transactions"),
        true,
        `${role} must see the transactions section`,
      );
    }
  });

  it("gates the brand page and its navigation entry on settings.branding.manage", () => {
    for (const role of ["staff", "supervisor"] as const) {
      assert.equal(canAccess("/org/brand", permissionsFor(role)), false);
      const keys =
        navigationFor(permissionsFor(role)).organization?.sections.map(
          (section) => section.key,
        ) ?? [];
      assert.equal(keys.includes("brand"), false);
    }
    for (const role of ["developer", "admin"] as const) {
      assert.equal(canAccess("/org/brand", permissionsFor(role)), true);
      const keys =
        navigationFor(permissionsFor(role)).organization?.sections.map(
          (section) => section.key,
        ) ?? [];
      assert.equal(keys.includes("brand"), true);
    }
  });
});

describe("module-gated navigation", () => {
  const financeOnly = new Set(["finance"]);
  const inventoryOnly = new Set(["inventory"]);
  const admin = permissionsFor("admin");

  it("hides inventory when the inventory module is off", () => {
    const keys = navigationFor(admin, financeOnly).modules.map(
      (group) => group.manifest.key,
    );
    assert.deepEqual(keys, ["finance"]);
  });

  it("hides finance when the finance module is off", () => {
    const keys = navigationFor(admin, inventoryOnly).modules.map(
      (group) => group.manifest.key,
    );
    assert.deepEqual(keys, ["inventory"]);
  });

  it("keeps the organization area in every organization", () => {
    const nav = navigationFor(admin, new Set([]));
    assert.deepEqual(nav.modules, []);
    assert.deepEqual(
      nav.organization?.sections.map((section) => section.key),
      [
        "overview",
        "members",
        "mcp",
        "parties",
        "roles",
        "accessReview",
        "audit",
        "brand",
        "plan",
      ],
    );
  });

  it("treats the organization area as always enabled", () => {
    const org = MODULE_REGISTRY.find((manifest) => manifest.key === "org");
    assert.ok(org);
    assert.equal(moduleEnabled(org, new Set([])), true);
  });
});

describe("module-gated routes", () => {
  it("maps each product route to its module", () => {
    assert.equal(routeModuleFor("/inventory"), "inventory");
    assert.equal(routeModuleFor("/inventory/locations"), "inventory");
    assert.equal(routeModuleFor("/inventory/catalog/items"), "inventory");
    assert.equal(routeModuleFor("/finance/transactions"), "finance");
    assert.equal(routeModuleFor("/people"), "people");
    assert.equal(routeModuleFor("/people/staff/abc"), "people");
  });

  it("leaves shared routes open to every module set", () => {
    for (const path of ["/", "/me", "/org/members", "/org/plan"]) {
      assert.equal(routeModuleFor(path), null);
      assert.equal(canUseModule(path, new Set([])), true, path);
    }
  });

  it("hides People unless the organization subscribed to it", () => {
    assert.equal(
      canUseModule("/people", new Set(["inventory", "finance"])),
      false,
    );
    assert.equal(canUseModule("/people", new Set(["people"])), true);
    const withoutPeople = navigationFor(
      permissionsFor("admin"),
      new Set(["inventory", "finance"]),
    );
    assert.equal(
      withoutPeople.modules.some((group) => group.manifest.key === "people"),
      false,
    );
    const withPeople = navigationFor(
      permissionsFor("admin"),
      new Set(["inventory", "finance", "people"]),
    );
    assert.equal(
      withPeople.modules.some((group) => group.manifest.key === "people"),
      true,
    );
  });

  it("gates the People screens on people.manage and people.payroll.read, not on the staff permission", () => {
    assert.equal(canAccess("/people", canOf(["users.staff.manage"])), false);
    assert.equal(canAccess("/people", canOf(["people.manage"])), false);
    assert.equal(
      canAccess("/people", canOf(["people.manage", "people.payroll.read"])),
      true,
    );
  });

  it("hides /inventory and /inventory/history from cashier without inventory permissions", () => {
    const cashier = canOf([
      "finance.entries.read.own",
      "finance.entries.write.own",
    ]);
    assert.equal(canAccess("/inventory", cashier), false);
    assert.equal(canAccess("/inventory/history", cashier), false);
  });

  it("refuses a route when its module is disabled", () => {
    assert.equal(canUseModule("/inventory/items", new Set(["finance"])), false);
    assert.equal(
      canUseModule("/finance/transactions", new Set(["inventory"])),
      false,
    );
    assert.equal(
      canUseModule("/finance/transactions", new Set(["finance"])),
      true,
    );
    assert.equal(
      canUseModule("/inventory/items", new Set(["inventory"])),
      true,
    );
  });

  it("allows cashier finance.entries.read.own on /finance and /finance/transactions and parties.read on /finance/providers", () => {
    const cashier = canOf([
      "finance.entries.read.own",
      "finance.entries.write.own",
    ]);
    assert.equal(canAccess("/finance", cashier), true);
    assert.equal(canAccess("/finance/transactions", cashier), true);
    assert.equal(canAccess("/finance/categories", cashier), false);

    const finance = navigationFor(cashier, ALL_MODULES).modules.find(
      (group) => group.manifest.key === "finance",
    );
    assert.deepEqual(
      finance?.sections.map((section) => section.key),
      ["overview", "transactions"],
    );

    const partiesOnly = canOf(["parties.read"]);
    assert.equal(canAccess("/finance", partiesOnly), true);
    assert.equal(canAccess("/finance/providers", partiesOnly), true);
  });
});

describe("discrepancies routes", () => {
  it("needs discrepancies.read on every module discrepancies route", () => {
    for (const path of [
      "/finance/discrepancies",
      "/inventory/discrepancies",
      "/sales/discrepancies",
      "/assets/discrepancies",
    ]) {
      assert.equal(canAccess(path, canOf([])), false, path);
      assert.equal(canAccess(path, canOf(["discrepancies.read"])), true, path);
    }
  });
});

describe("assets routes", () => {
  it("gates /assets, /assets/[id], and /assets/counts on assets.read and the assets module", () => {
    for (const path of ["/assets", "/assets/a-1", "/assets/counts"]) {
      assert.equal(canAccess(path, canOf([])), false, path);
      assert.equal(canAccess(path, canOf(["assets.read"])), true, path);
      assert.equal(routeModuleFor(path), "assets", path);
      assert.equal(canUseModule(path, new Set(["finance"])), false, path);
      assert.equal(canUseModule(path, new Set(["assets"])), true, path);
    }
  });
});
