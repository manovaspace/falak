// Unit tests for route discovery, planning, and failure-key stability.
// Run: node --test scripts/ui-gallery/
import assert from "node:assert/strict";
import { dirname, join } from "node:path";
import { test } from "node:test";
import { fileURLToPath } from "node:url";
import { isExpectedSignedOut, isExpectedSignedOutConsole } from "./capture.mjs";
import {
  axeDetail,
  consoleDetail,
  failureKey,
  failuresOf,
  httpDetail,
  newFailureKeys,
  parseBaseline,
  serializeBaseline,
  stableDetail,
} from "./failures.mjs";
import {
  discoverRouteTemplates,
  fillSegment,
  isDynamicRoute,
  makeFilter,
  pageFileToRoute,
  planRoutes,
  slugOf,
} from "./routes.mjs";

const HERE = dirname(fileURLToPath(import.meta.url));
const APP_DIR = join(HERE, "..", "..", "apps", "web", "src", "app");

test("pageFileToRoute drops route groups, page.tsx and the src/app prefix", () => {
  assert.equal(pageFileToRoute("(ops)/page.tsx"), "/");
  assert.equal(pageFileToRoute("(auth)/login/page.tsx"), "/login");
  assert.equal(pageFileToRoute("(auth)/invite/page.tsx"), "/invite");
  assert.equal(pageFileToRoute("privacy/page.tsx"), "/privacy");
  assert.equal(pageFileToRoute("(ops)/inventory/page.tsx"), "/inventory");
  assert.equal(pageFileToRoute("(ops)/(nested)/x/page.tsx"), "/x");
  assert.equal(
    pageFileToRoute("(ops)/inventory/catalog/[kind]/page.tsx"),
    "/inventory/catalog/[kind]",
  );
  assert.equal(
    pageFileToRoute("(ops)/people/staff/[id]/page.tsx"),
    "/people/staff/[id]",
  );
});

test("isDynamicRoute detects bracket segments only", () => {
  assert.equal(isDynamicRoute("/inventory/catalog/[kind]"), true);
  assert.equal(isDynamicRoute("/people/staff/[id]"), true);
  assert.equal(isDynamicRoute("/inventory"), false);
  assert.equal(isDynamicRoute("/"), false);
});

test("fillSegment replaces the dynamic segment with an encoded value", () => {
  assert.equal(
    fillSegment("/inventory/catalog/[kind]", "items"),
    "/inventory/catalog/items",
  );
  assert.equal(fillSegment("/people/staff/[id]", "a b"), "/people/staff/a%20b");
});

test("slugOf gives filesystem-safe names", () => {
  assert.equal(slugOf("/"), "root");
  assert.equal(slugOf("/inventory/catalog/items"), "inventory-catalog-items");
  assert.equal(slugOf("/finance/categories/x?"), "finance-categories-x");
});

test("makeFilter matches substrings and regexes against the route path", () => {
  const regexFilter = makeFilter("^/(login|finance/categories.*|inventory)$");
  assert.equal(regexFilter("/login"), true);
  assert.equal(regexFilter("/finance/categories/[id]"), true);
  assert.equal(regexFilter("/inventory"), true);
  assert.equal(regexFilter("/inventory/items"), false);
  assert.equal(makeFilter("catalog")("/inventory/catalog"), true);
  assert.equal(makeFilter(null)("/anything"), true);
});

test("discoverRouteTemplates finds the real app pages", async () => {
  const routes = await discoverRouteTemplates(APP_DIR);
  assert.ok(routes.includes("/"));
  assert.ok(routes.includes("/login"));
  assert.ok(routes.includes("/inventory/catalog/[kind]"));
  assert.ok(routes.every((route) => !/[()]/.test(route)));
  assert.deepEqual(routes, [...routes].sort());
});

const CONFIG = {
  dynamic: {
    "/inventory/catalog/[kind]": { values: ["items", "reasons"] },
    "/finance/categories/[id]": {
      from: "/finance/categories",
      link: "^/finance/categories/[^/?#]+$",
    },
  },
  public: ["/login"],
  skip: { "/falak-home": "bare host" },
};

test("planRoutes sorts discovered routes into public, auth, pending, skipped and warnings", () => {
  const templates = [
    "/",
    "/falak-home",
    "/finance/categories/[id]",
    "/inventory/catalog/[kind]",
    "/login",
    "/people/staff/[id]",
  ];
  const plan = planRoutes({ templates, config: CONFIG, matches: () => true });
  assert.deepEqual(plan.items, [
    { mode: "auth", template: "/", routes: ["/"] },
    {
      mode: "pending",
      template: "/finance/categories/[id]",
      from: "/finance/categories",
      link: "^/finance/categories/[^/?#]+$",
    },
    {
      mode: "auth",
      template: "/inventory/catalog/[kind]",
      routes: ["/inventory/catalog/items", "/inventory/catalog/reasons"],
    },
    { mode: "public", template: "/login" },
  ]);
  assert.deepEqual(plan.skipped, [
    { route: "/falak-home", reason: "bare host" },
  ]);
  assert.deepEqual(plan.warnings, [
    "unresolved dynamic route /people/staff/[id]: no entry in routes.config.mjs",
  ]);
});

test("planRoutes applies the filter to the template path", () => {
  const plan = planRoutes({
    templates: ["/", "/login", "/inventory/catalog/[kind]"],
    config: CONFIG,
    matches: makeFilter("^/$"),
  });
  assert.deepEqual(plan.items, [
    { mode: "auth", template: "/", routes: ["/"] },
  ]);
});

test("failureKey is stable for identical inputs and distinct across fields", () => {
  const key = failureKey("/login", 390, "http", "404 /api/v1/x");
  assert.equal(key, failureKey("/login", 390, "http", "404 /api/v1/x"));
  assert.notEqual(key, failureKey("/login", 768, "http", "404 /api/v1/x"));
  assert.equal(key, "/login|390|http|404 /api/v1/x");
});

test("consoleDetail replaces digits, collapses whitespace and truncates to 120", () => {
  assert.equal(
    consoleDetail("Failed 12 times\n  at line 7"),
    consoleDetail("Failed 98 times at line 3"),
  );
  assert.equal(consoleDetail("Error 42"), "Error ##");
  assert.equal(consoleDetail("x".repeat(300)).length, 120);
});

test("httpDetail and axeDetail build the stable detail strings", () => {
  assert.equal(
    httpDetail(500, "/api/v1/people/state"),
    "500 /api/v1/people/state",
  );
  assert.equal(
    axeDetail({ id: "color-contrast", targets: ["main .btn", "x"] }),
    "color-contrast main .btn",
  );
  assert.equal(axeDetail({ id: "label", targets: [] }), "label");
});

function capture(width, overrides = {}) {
  return {
    width,
    overflow: { document: false, elements: [] },
    smallTargets: [],
    unnamed: [],
    console: [],
    http: [],
    axe: [],
    ...overrides,
  };
}

test("failuresOf gates overflow to 390 px and dedupes keys", () => {
  const overflow = {
    overflow: { document: true, elements: ["div.wide", "div.wide"] },
  };
  const at390 = failuresOf("/inventory", capture(390, overflow));
  assert.deepEqual(
    at390.map((f) => f.key),
    ["/inventory|390|overflow|document", "/inventory|390|overflow|div.wide"],
  );
  assert.deepEqual(failuresOf("/inventory", capture(1440, overflow)), []);
});

test("failuresOf keeps small targets at all listed widths and console digits stable", () => {
  const small = capture(768, {
    smallTargets: [{ el: 'button.x "Save"', w: 30, h: 30 }],
    console: ["Request 123 failed"],
  });
  const keys = failuresOf("/people", small).map((f) => f.key);
  assert.deepEqual(keys, [
    '/people|768|smallTargets|button.x "Save"',
    "/people|768|console|Request ### failed",
  ]);
  const same = capture(768, {
    smallTargets: [{ el: 'button.x "Save"', w: 44, h: 20 }],
    console: ["Request 999 failed"],
  });
  assert.deepEqual(
    failuresOf("/people", same).map((f) => f.key),
    keys,
  );
});

test("baseline serialization is sorted and round-trips; new keys are the set difference", () => {
  const text = serializeBaseline([
    "/b|390|http|1",
    "/a|390|http|1",
    "/a|390|http|1",
  ]);
  assert.equal(
    text,
    '{\n  "keys": [\n    "/a|390|http|1",\n    "/b|390|http|1"\n  ]\n}\n',
  );
  const known = parseBaseline(text);
  assert.deepEqual(parseBaseline('["x"]'), new Set(["x"]));
  assert.deepEqual(newFailureKeys(["/c|390|http|1", "/a|390|http|1"], known), [
    "/c|390|http|1",
  ]);
});

test("expected signed-out 401 is only the refresh call, on both the response and console check", () => {
  assert.equal(isExpectedSignedOut("/api/v1/auth/refresh", 401), true);
  assert.equal(isExpectedSignedOut("/api/v1/auth/refresh", 500), false);
  assert.equal(isExpectedSignedOut("/api/v1/inventory/items", 401), false);
  const text =
    "Failed to load resource: the server responded with a status of 401 (Unauthorized)";
  assert.equal(
    isExpectedSignedOutConsole(
      text,
      "https://fryto.example/api/v1/auth/refresh",
    ),
    true,
  );
  assert.equal(
    isExpectedSignedOutConsole(text, "https://fryto.example/api/v1/other"),
    false,
  );
  assert.equal(
    isExpectedSignedOutConsole(
      "Failed to load resource: the server responded with a status of 500 (Internal Server Error)",
      "https://fryto.example/api/v1/auth/refresh",
    ),
    false,
  );
  assert.equal(isExpectedSignedOutConsole(text, ""), true);
  assert.equal(isExpectedSignedOutConsole("Uncaught TypeError: x", ""), false);
});

test("stableDetail replaces UUIDs and 8+ hex or digit runs, keeps short tokens", () => {
  assert.equal(
    stableDetail("button#activity-item-6404a668-1111-2222-3333-444455556666"),
    "button#activity-item-#",
  );
  assert.equal(stableDetail("li.row-deadbeef12 x"), "li.row-# x");
  assert.equal(stableDetail("order 12345678 paid"), "order # paid");
  assert.equal(stableDetail("ab12 c3d4"), "ab12 c3d4");
  assert.equal(stableDetail("#"), "#");
  const once = stableDetail("a 6404a668-1111-2222-3333-444455556666 b");
  assert.equal(stableDetail(once), once);
});

test("failuresOf keys by template and collapses identical keys into a count", () => {
  const capture = {
    width: 768,
    overflow: { document: false, elements: [] },
    smallTargets: [
      {
        el: 'button#row-6404a668-1111-2222-3333-444455556666 "×"',
        w: 20,
        h: 20,
      },
      {
        el: 'button#row-0a0b0c0d-1111-2222-3333-444455556666 "×"',
        w: 20,
        h: 20,
      },
      { el: 'a.x "Open"', w: 30, h: 30 },
    ],
    unnamed: [],
    console: [],
    http: [],
    axe: [],
  };
  const failures = failuresOf("/finance/categories/[id]", capture);
  assert.deepEqual(
    failures.map((f) => [f.key, f.count]),
    [
      ['/finance/categories/[id]|768|smallTargets|button#row-# "×"', 2],
      ['/finance/categories/[id]|768|smallTargets|a.x "Open"', 1],
    ],
  );
});
