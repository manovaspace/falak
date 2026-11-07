import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  canAccess,
  canUseModule,
  NAV_ITEMS,
  navItemsFor,
  ROUTE_RULES,
  routeModuleFor,
  routeRuleFor,
} from "./access";
import type { SessionRole } from "./auth-client";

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
    "receipts.read",
    "receipts.write",
    "receipts.export",
    "receipts.payments.record",
    "users.staff.manage",
    "users.admins.manage",
    "system.manage",
    "reports.read",
    "people.manage",
    "iam.roles.read",
    "iam.roles.manage",
    "iam.assignments.manage",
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
    "receipts.read",
    "receipts.write",
    "receipts.export",
    "receipts.payments.record",
    "users.staff.manage",
    "reports.read",
    "people.manage",
    "iam.roles.read",
    "iam.roles.manage",
    "iam.assignments.manage",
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

const permissionsFor = (role: SessionRole) => new Set(ROLE_PERMISSIONS[role]);

type RouteExpectation = {
  path: string;
  // Listed in the same order as ROLES.
  allowed: [boolean, boolean, boolean, boolean];
};

const ROUTE_MATRIX: readonly RouteExpectation[] = [
  { path: "/", allowed: [true, true, true, true] },
  { path: "/inventory", allowed: [true, true, true, false] },
  { path: "/catalog", allowed: [true, true, false, false] },
  { path: "/team", allowed: [true, true, false, false] },
  { path: "/people", allowed: [true, true, false, false] },
  { path: "/reports", allowed: [true, true, false, false] },
  { path: "/settings", allowed: [true, true, true, true] },
  { path: "/settings/roles", allowed: [true, true, false, false] },
  { path: "/settings/users", allowed: [true, true, false, false] },
  { path: "/settings/activity", allowed: [true, true, false, false] },
  {
    path: "/settings/brand",
    allowed: [true, true, false, false],
  },
  { path: "/activity", allowed: [true, true, true, true] },
  // Route rule is null by decision: the receipts page keeps its own
  // `receipts.read` gate and copy. Navigation hides the tab instead.
  { path: "/receipts", allowed: [true, true, true, true] },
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
    assert.equal(routeRuleFor("/catalog/items").path, "/catalog");
    assert.equal(routeRuleFor("/people/config").path, "/people");
    assert.equal(routeRuleFor("/activity/items").path, "/activity");
    assert.equal(routeRuleFor("/inventory/").path, "/inventory");
    assert.equal(routeRuleFor("/settings").path, "/settings");
    assert.equal(routeRuleFor("/settings/roles").path, "/settings/roles");
    assert.equal(routeRuleFor("/settings/users").path, "/settings/users");
    assert.equal(routeRuleFor("/settings/activity").path, "/settings/activity");
  });

  it("never matches a prefix inside another segment", () => {
    assert.equal(routeRuleFor("/teams").permission, null);
    assert.equal(routeRuleFor("/inventoryx").permission, null);
  });

  it("normalizes query strings and trailing slashes", () => {
    assert.equal(canAccess("/inventory?filter=low", new Set<string>()), false);
    assert.equal(canAccess("/inventory/", new Set<string>()), false);
  });

  it("applies the same decision to nested routes", () => {
    const staff = permissionsFor("staff");
    const supervisor = permissionsFor("supervisor");
    assert.equal(canAccess("/inventory/locations", staff), false);
    assert.equal(canAccess("/inventory/locations", supervisor), true);
    assert.equal(canAccess("/catalog/items", supervisor), false);
    assert.equal(canAccess("/catalog/items", permissionsFor("admin")), true);
    assert.equal(canAccess("/people/config", staff), false);
    assert.equal(canAccess("/activity/items", staff), true);
  });

  it("keeps the root and unknown paths open for every role", () => {
    for (const role of ROLES) {
      assert.equal(canAccess("/", permissionsFor(role)), true);
      assert.equal(canAccess("/unknown/deep/path", permissionsFor(role)), true);
    }
  });

  it("declares a rule for every protected destination", () => {
    const paths = ROUTE_RULES.map((rule) => rule.path);
    assert.deepEqual(paths, [
      "/inventory",
      "/catalog",
      "/team",
      "/people",
      "/reports",
      "/settings/brand",
      "/settings",
      "/settings/roles",
      "/settings/users",
      "/settings/activity",
      "/",
      "/activity",
      "/receipts",
    ]);
  });
});

describe("access manifest navigation", () => {
  it("orders the rail and mobile destinations", () => {
    assert.deepEqual(
      NAV_ITEMS.map((item) => item.key),
      [
        "home",
        "balance",
        "operations",
        "receipts",
        "history",
        "reports",
        "catalog",
        "team",
        "people",
        "settings",
        "brand",
      ],
    );
  });

  it("uses the session permissions for every entry", () => {
    assert.equal(
      navItemsFor(new Set()).some((item) => item.key === "home"),
      true,
    );
    assert.equal(
      navItemsFor(new Set()).some((item) => item.key === "balance"),
      false,
    );
    assert.equal(
      navItemsFor(new Set(["inventory.balance.read"])).some(
        (item) => item.key === "balance",
      ),
      true,
    );
    assert.equal(
      navItemsFor(new Set(["inventory.catalog.read"])).some(
        (item) => item.key === "catalog",
      ),
      false,
    );
  });

  it("hides receipts from roles the receipts page denies", () => {
    for (const role of ["supervisor", "staff"] as const) {
      assert.equal(
        navItemsFor(permissionsFor(role)).some(
          (item) => item.key === "receipts",
        ),
        false,
        `${role} must not see the receipts tab`,
      );
    }
    for (const role of ["developer", "admin"] as const) {
      assert.equal(
        navItemsFor(permissionsFor(role)).some(
          (item) => item.key === "receipts",
        ),
        true,
        `${role} must see the receipts tab`,
      );
    }
  });

  it("returns the expected item set for staff, supervisor and admin", () => {
    assert.deepEqual(
      navItemsFor(permissionsFor("staff")).map((item) => item.key),
      ["home", "operations", "history", "settings"],
    );
    assert.deepEqual(
      navItemsFor(permissionsFor("supervisor")).map((item) => item.key),
      ["home", "balance", "operations", "history", "settings"],
    );
    assert.deepEqual(
      navItemsFor(permissionsFor("admin")).map((item) => item.key),
      [
        "home",
        "balance",
        "operations",
        "receipts",
        "history",
        "reports",
        "catalog",
        "team",
        "people",
        "settings",
        "brand",
      ],
    );
  });

  it("gates the brand screen and its nav entry on settings.branding.manage", () => {
    for (const role of ["staff", "supervisor"] as const) {
      assert.equal(canAccess("/settings/brand", permissionsFor(role)), false);
      assert.equal(
        navItemsFor(permissionsFor(role)).some((item) => item.key === "brand"),
        false,
      );
    }
    for (const role of ["developer", "admin"] as const) {
      assert.equal(canAccess("/settings/brand", permissionsFor(role)), true);
      assert.equal(
        navItemsFor(permissionsFor(role)).some((item) => item.key === "brand"),
        true,
      );
    }
  });

  it("keeps management entries out of the mobile bar", () => {
    const mobile = navItemsFor(permissionsFor("admin")).filter(
      (item) => item.section !== "management",
    );
    assert.deepEqual(
      mobile.map((item) => item.key),
      ["home", "balance", "operations", "receipts", "history"],
    );
  });
});

describe("module-gated navigation", () => {
  const financeOnly = new Set(["finance"]);
  const inventoryOnly = new Set(["inventory"]);
  const admin = permissionsFor("admin");

  it("hides inventory entries when the inventory module is off", () => {
    const keys = navItemsFor(admin, financeOnly).map((item) => item.key);
    assert.equal(keys.includes("balance"), false);
    assert.equal(keys.includes("catalog"), false);
    assert.equal(keys.includes("history"), false);
    assert.equal(keys.includes("operations"), true);
    assert.equal(keys.includes("receipts"), true);
  });

  it("hides finance entries when the finance module is off", () => {
    const keys = navItemsFor(admin, inventoryOnly).map((item) => item.key);
    assert.equal(keys.includes("receipts"), false);
    assert.equal(keys.includes("balance"), true);
    assert.equal(keys.includes("catalog"), true);
    assert.equal(keys.includes("history"), true);
  });

  it("keeps module-free destinations in every organization", () => {
    const keys = navItemsFor(admin, new Set()).map((item) => item.key);
    assert.deepEqual(keys, ["home", "reports", "team", "settings", "brand"]);
  });
});

describe("module-gated routes", () => {
  it("maps each product route to its module", () => {
    assert.equal(routeModuleFor("/inventory"), "inventory");
    assert.equal(routeModuleFor("/inventory/locations"), "inventory");
    assert.equal(routeModuleFor("/catalog/items"), "inventory");
    assert.equal(routeModuleFor("/activity/items"), "inventory");
    assert.equal(routeModuleFor("/receipts"), "finance");
    assert.equal(routeModuleFor("/receipts/abc"), "finance");
    assert.equal(routeModuleFor("/people"), "people");
    assert.equal(routeModuleFor("/people/config"), "people");
  });

  it("leaves shared routes open to every module set", () => {
    for (const path of ["/", "/settings", "/team", "/reports"]) {
      assert.equal(routeModuleFor(path), null);
      assert.equal(canUseModule(path, new Set()), true, path);
    }
  });

  it("hides People unless the organization subscribed to it", () => {
    const admin = permissionsFor("admin");
    assert.equal(
      canUseModule("/people", new Set(["inventory", "finance"])),
      false,
    );
    assert.equal(canUseModule("/people", new Set(["people"])), true);
    const withoutPeople = navItemsFor(admin, new Set(["inventory", "finance"]));
    assert.equal(
      withoutPeople.some((item) => item.key === "people"),
      false,
    );
    const withPeople = navItemsFor(
      admin,
      new Set(["inventory", "finance", "people"]),
    );
    assert.equal(
      withPeople.some((item) => item.key === "people"),
      true,
    );
  });

  it("gates the People screens on people.manage, not on the staff permission", () => {
    assert.equal(canAccess("/people", new Set(["users.staff.manage"])), false);
    assert.equal(canAccess("/people", new Set(["people.manage"])), true);
  });

  it("refuses a route when its module is disabled", () => {
    assert.equal(canUseModule("/inventory", new Set(["finance"])), false);
    assert.equal(canUseModule("/receipts", new Set(["inventory"])), false);
    assert.equal(canUseModule("/receipts", new Set(["finance"])), true);
    assert.equal(canUseModule("/inventory", new Set(["inventory"])), true);
  });
});
