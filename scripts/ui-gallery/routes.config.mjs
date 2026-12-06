// Route overrides for the UI gallery. Routes themselves are discovered from
// apps/web/src/app at run time; this file only says how to fill dynamic
// segments, which routes are public, and which are not served on a tenant host.

export default {
  // Route -> how to fill its dynamic segment(s).
  dynamic: {
    // Values of CATALOG_KINDS (apps/web/src/features/inventory/CatalogPage.tsx).
    "/inventory/catalog/[kind]": {
      values: ["items", "locations", "categories", "reasons"],
    },
    // First <a href> on `from` whose pathname matches `link`.
    "/finance/categories/[id]": {
      from: "/finance/categories",
      link: "^/finance/categories/[^/?#]+$",
    },
    "/inventory/history/[id]": {
      from: "/inventory/history",
      link: "^/inventory/history/(?!items)[^/?#]+$",
    },
    "/people/staff/[id]": {
      from: "/people/staff",
      link: "^/people/staff/[^/?#]+$",
    },
  },
  // Visited before login, in an unauthenticated context.
  public: [
    "/login",
    "/privacy",
    "/tenant-not-found",
    "/tenant-unavailable",
    "/invite",
  ],
  // Not reachable on a tenant host; listed with the reason in the report.
  skip: {
    "/falak-home": "bare-host workspace opener, not served on a tenant host",
  },
};
