// Route discovery and planning. No Playwright import here, so unit tests stay light.
import { readdir } from "node:fs/promises";
import { join } from "node:path";

const NAV_TIMEOUT_MS = 30_000;
const GROUP_SEGMENT = /^\(.+\)$/;
const DYNAMIC_SEGMENT = /\[[^\]]+\]/;

// src/app-relative page file -> route template, e.g. "(ops)/inventory/page.tsx" -> "/inventory".
export function pageFileToRoute(relPath) {
  const segments = relPath
    .split(/[\\/]/)
    .filter((s) => s !== "" && s !== "page.tsx" && !GROUP_SEGMENT.test(s));
  return `/${segments.join("/")}`;
}

export function isDynamicRoute(route) {
  return DYNAMIC_SEGMENT.test(route);
}

function countDynamic(route) {
  return (route.match(/\[[^\]]+\]/g) ?? []).length;
}

// Fills the single dynamic segment of a template with a concrete value.
export function fillSegment(template, value) {
  const encoded = encodeURIComponent(value);
  return template.replace(/\[[^\]]+\]/, () => encoded);
}

// Filesystem-safe name for a route, used for screenshot files and report anchors.
export function slugOf(route) {
  const slug = route
    .replace(/^\/+/, "")
    .replace(/[^\p{L}\p{N}]+/gu, "-")
    .replace(/^-|-$/g, "");
  return slug || "root";
}

// Walks src/app and returns sorted, unique route templates.
export async function discoverRouteTemplates(appDir) {
  const pageFiles = [];
  await walkPages(appDir, "", pageFiles);
  return [...new Set(pageFiles.map(pageFileToRoute))].sort();
}

async function walkPages(appDir, rel, out) {
  const entries = await readdir(join(appDir, rel), { withFileTypes: true });
  for (const entry of entries) {
    const childRel = rel ? `${rel}/${entry.name}` : entry.name;
    if (entry.isDirectory()) {
      // Private folders (_x) and parallel-route slots (@x) are not URL segments.
      if (entry.name.startsWith("_") || entry.name.startsWith("@")) continue;
      await walkPages(appDir, childRel, out);
    } else if (entry.isFile() && entry.name === "page.tsx") {
      out.push(childRel);
    }
  }
}

// --routes filter: substring of the route template, or a regex that matches it.
export function makeFilter(spec) {
  if (!spec) return () => true;
  let regex = null;
  try {
    regex = new RegExp(spec);
  } catch {
    regex = null;
  }
  return (route) => route.includes(spec) || regex?.test(route) === true;
}

// Turns discovered templates into plan items, in discovery order:
//   public  -> captured before sign-in
//   auth    -> concrete routes known now (static, or dynamic with config values)
//   pending -> dynamic with config `from`/`link`, resolved after sign-in
export function planRoutes({ templates, config, matches }) {
  const items = [];
  const skipped = [];
  const warnings = [];
  const publicRoutes = new Set(config.public ?? []);
  for (const template of templates) {
    if (!matches(template)) continue;
    const skipReason = config.skip?.[template];
    if (skipReason) {
      skipped.push({ route: template, reason: skipReason });
    } else if (publicRoutes.has(template)) {
      items.push({ mode: "public", template });
    } else if (!isDynamicRoute(template)) {
      items.push({ mode: "auth", template, routes: [template] });
    } else {
      const planned = planDynamic(template, config.dynamic?.[template]);
      if (planned.warning) warnings.push(planned.warning);
      else items.push(planned.item);
    }
  }
  return { items, skipped, warnings };
}

function planDynamic(template, spec) {
  if (!spec) {
    return {
      warning: `unresolved dynamic route ${template}: no entry in routes.config.mjs`,
    };
  }
  if (countDynamic(template) !== 1) {
    return {
      warning: `unresolved dynamic route ${template}: only one dynamic segment is supported`,
    };
  }
  if (Array.isArray(spec.values)) {
    return {
      item: {
        mode: "auth",
        template,
        routes: spec.values.map((value) => fillSegment(template, value)),
      },
    };
  }
  if (spec.from && spec.link) {
    return {
      item: { mode: "pending", template, from: spec.from, link: spec.link },
    };
  }
  return {
    warning: `unresolved dynamic route ${template}: config needs values, or from and link`,
  };
}

// Visits `item.from` (signed in) and returns the pathname of the first same-origin
// link matching `item.link`, or null with the caller warning.
export async function resolveLinkRoute(page, base, item) {
  const origin = new URL(base).origin;
  await page
    .goto(new URL(item.from, base).href, {
      waitUntil: "networkidle",
      timeout: NAV_TIMEOUT_MS,
    })
    .catch(() => undefined);
  const hrefs = await page.$$eval("a[href]", (anchors) =>
    anchors.map((a) => a.getAttribute("href") ?? ""),
  );
  const linkRegex = new RegExp(item.link);
  for (const href of hrefs) {
    let url;
    try {
      url = new URL(href, base);
    } catch {
      continue;
    }
    if (url.origin === origin && linkRegex.test(url.pathname)) {
      return url.pathname;
    }
  }
  return null;
}
