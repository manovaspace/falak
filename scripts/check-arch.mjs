#!/usr/bin/env node
// Import-direction rules for apps/web/src (plans/004, wave 0.2).
// Each rule forbids one kind of import. Files that already break a rule are
// listed in the rule's allowlist with the exact number of offending imports.
// Shrink-only: a file with more offending imports than allowed fails; a file
// with fewer fails as "stale allowlist" until the count is lowered or removed.
//
// Usage: node scripts/check-arch.mjs [--json]
import fs from "node:fs";
import path from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";

const ROOT = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
const SRC = path.join(ROOT, "apps/web/src");
const PREFIX = "apps/web/src/";
const SCANNED_EXT = new Set([".ts", ".tsx"]);
const IMPORT_RE =
  /(?:^|[\s;])(?:import|export)\s[^"'`;]*?from\s*["']([^"']+)["']|(?:^|[\s;])import\s*["']([^"']+)["']|import\(\s*["']([^"']+)["']\s*\)/gm;

// The feature folder a path belongs to ("features/org/x.ts" -> "org"), or null.
export function featureOf(file) {
  const m = /^features\/([^/]+)(?:\/|$)/.exec(file ?? "");
  return m ? m[1] : null;
}

// Rule: id, the source area it applies to, what it forbids, and the reason.
// `forbids` receives the import specifier, the resolved target (relative to
// apps/web/src, forward slashes, or null for a package) and the importing file.
export const RULES = [
  {
    id: "lib-no-components",
    why: "lib/ is the logic layer; it must not depend on presentational components (plans/004).",
    applies: (file) => file.startsWith("lib/"),
    forbids: (_spec, target) =>
      target !== null &&
      (target.startsWith("components/") || target === "components"),
    allow: {},
  },
  {
    id: "shared-no-components",
    why: "shared/ is cross-feature code below the screens; it must not depend on components/ or modules/ (plans/004 wave 3).",
    applies: (file) => file.startsWith("shared/"),
    forbids: (_spec, target) =>
      target !== null &&
      (target.startsWith("components/") ||
        target === "components" ||
        target.startsWith("modules/")),
    allow: {},
  },
  {
    id: "lower-layers-no-features",
    why: "lib/, shared/ and modules/ sit below the feature screens; they must not depend on features/ (plans/004 wave 3).",
    applies: (file) =>
      file.startsWith("lib/") ||
      file.startsWith("shared/") ||
      file.startsWith("modules/"),
    forbids: (_spec, target) => featureOf(target) !== null,
    allow: {},
  },
  {
    id: "feature-public-api",
    why: "components/, shell/ and other features import a feature only through features/<name>/index.ts. Route files in app/ may render a feature screen directly; lib/, shared/ and modules/ may not import features at all (plans/004 wave 3).",
    applies: (file) =>
      file.startsWith("components/") ||
      file.startsWith("features/") ||
      file.startsWith("shell/"),
    forbids: (_spec, target, file) => {
      const feature = featureOf(target);
      if (feature === null || feature === featureOf(file)) return false;
      return (
        target !== `features/${feature}` &&
        target !== `features/${feature}/index`
      );
    },
    allow: {},
  },
  {
    id: "shell-only-from-app",
    why: "shell/ is the app frame (navigation, launcher, access screens); only app/ routes and the shell itself import it, never components/, features/, lib/ or shared/ (plans/004 wave 3).",
    applies: (file) => !file.startsWith("app/") && !file.startsWith("shell/"),
    forbids: (_spec, target) =>
      target !== null && (target === "shell" || target.startsWith("shell/")),
    allow: {},
  },
  {
    id: "feature-model-pure",
    why: "A feature's model/ files, *.fetchers.ts and api/keys.ts are plain TypeScript: no React, TanStack Query or UI kit, so they are unit-tested without rendering (plans/004 wave 3.2).",
    applies: (file) =>
      !file.includes(".test.") &&
      featureOf(file) !== null &&
      (/^features\/[^/]+\/model\//.test(file) ||
        /^features\/[^/]+\/api\/(?:keys|[^/]+\.fetchers)\.ts$/.test(file)),
    forbids: (spec) =>
      spec === "react" ||
      spec.startsWith("react/") ||
      spec === "react-dom" ||
      spec === "@tanstack/react-query" ||
      spec === "@manovaspace/ui" ||
      spec.startsWith("@manovaspace/ui/"),
    allow: {},
  },
  {
    id: "components-no-query-client",
    why: "Components read server state through a feature hook (a .ts file in the feature), not TanStack Query directly (plans/004 wave 3).",
    applies: (file) =>
      !file.includes(".test.") &&
      (file.startsWith("components/") ||
        (file.startsWith("features/") && file.endsWith(".tsx"))),
    forbids: (spec) => spec === "@tanstack/react-query",
    allow: {},
  },
  {
    id: "no-generated-global-client",
    why: "The generated global client (api/generated/client) has no auth; web code reaches the API through opsApi in shared/api.ts (plans/004 wave 3.4). Type-only imports from api/generated stay allowed.",
    applies: () => true,
    tests: true,
    forbids: (spec) =>
      spec === "@falak/core/api/generated/client" ||
      spec.startsWith("@falak/core/api/generated/client"),
    allow: {},
  },
  {
    id: "api-client-from-shared",
    why: "Components and features reach the API client only through shared/api.ts (opsApi, OpsApiError) and feature hooks, never @falak/core/api/client directly. Tests may build a client over a fake request (plans/004 wave 3.4).",
    applies: (file) => !file.includes(".test.") && !file.startsWith("shared/"),
    forbids: (spec) => spec === "@falak/core/api/client",
    allow: {},
  },
];

// Route files (app/**/page.tsx and app/**/layout.tsx) are server components.
// The directive is text, not an import, so it has its own check. The allowlist
// is empty: no route file may carry the directive (issue 943).
export const ROUTE_CLIENT_RULE = {
  id: "route-use-client",
  why: "Route files must be server components: move the client code into a screen under features/ or shell/, and render that screen from the route file.",
  allow: {},
};

const ROUTE_FILE_RE = /^app\/(?:.+\/)?(?:page|layout)\.tsx$/;

// True when the first statement of the file is the "use client" directive,
// after any leading whitespace or comments.
export function hasUseClientDirective(text) {
  const body = text.replace(/^(?:\s|\/\/[^\n]*|\/\*[\s\S]*?\*\/)*/, "");
  return /^["']use client["']/.test(body);
}

function walk(dir, out = []) {
  for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
    const full = path.join(dir, entry.name);
    if (entry.isDirectory()) walk(full, out);
    else if (SCANNED_EXT.has(path.extname(entry.name))) out.push(full);
  }
  return out;
}

// Resolve a relative specifier to a path relative to apps/web/src, or null.
function resolveTarget(fromFile, spec) {
  if (!spec.startsWith(".")) {
    // Path alias "@/..." maps to src; bare packages are not local.
    if (spec.startsWith("@/")) return spec.slice(2);
    return null;
  }
  const abs = path.resolve(path.dirname(path.join(SRC, fromFile)), spec);
  return path.relative(SRC, abs).split(path.sep).join("/");
}

export function importsOf(text) {
  const specs = [];
  for (const m of text.matchAll(IMPORT_RE)) {
    specs.push(m[1] ?? m[2] ?? m[3]);
  }
  return specs;
}

export function countViolations(rule, file, text) {
  const hits = [];
  for (const spec of importsOf(text)) {
    const target = resolveTarget(file, spec);
    if (rule.forbids(spec, target, file)) hits.push(spec);
  }
  return hits;
}

export function runAll(srcDir = SRC) {
  const failing = [];
  const stale = [];
  const counts = {};
  for (const rule of RULES) {
    counts[rule.id] = {};
    for (const abs of walk(srcDir)) {
      const file = path.relative(srcDir, abs).split(path.sep).join("/");
      if (!rule.applies(file)) continue;
      if (file.includes(".test.") && !rule.tests) continue;
      const hits = countViolations(rule, file, fs.readFileSync(abs, "utf8"));
      if (hits.length > 0) counts[rule.id][file] = hits.length;
    }
    const allowed = rule.allow;
    for (const [file, n] of Object.entries(counts[rule.id])) {
      const max = allowed[file] ?? 0;
      if (n > max)
        failing.push({ rule: rule.id, file, found: n, allowed: max });
    }
    for (const [file, max] of Object.entries(allowed)) {
      const n = counts[rule.id][file] ?? 0;
      if (n < max) stale.push({ rule: rule.id, file, found: n, allowed: max });
    }
  }
  counts[ROUTE_CLIENT_RULE.id] = {};
  for (const abs of walk(srcDir)) {
    const file = path.relative(srcDir, abs).split(path.sep).join("/");
    if (!ROUTE_FILE_RE.test(file)) continue;
    if (hasUseClientDirective(fs.readFileSync(abs, "utf8"))) {
      counts[ROUTE_CLIENT_RULE.id][file] = 1;
    }
  }
  for (const [file, n] of Object.entries(counts[ROUTE_CLIENT_RULE.id])) {
    const max = ROUTE_CLIENT_RULE.allow[file] ?? 0;
    if (n > max) {
      failing.push({
        rule: ROUTE_CLIENT_RULE.id,
        file,
        found: n,
        allowed: max,
      });
    }
  }
  return { failing, stale, counts };
}

export function printReport(result) {
  const lines = [];
  for (const f of result.failing) {
    if (f.rule === ROUTE_CLIENT_RULE.id) {
      lines.push(
        `${PREFIX}${f.file} starts with "use client". ${ROUTE_CLIENT_RULE.why}`,
      );
      continue;
    }
    lines.push(
      `${PREFIX}${f.file}: ${f.found} import(s) break ${f.rule} (allowed ${f.allowed}). ${RULES.find((r) => r.id === f.rule).why}`,
    );
  }
  for (const s of result.stale) {
    lines.push(
      `${PREFIX}${s.file}: allowlist for ${s.rule} is stale (found ${s.found}, allowed ${s.allowed}). Lower the count in scripts/check-arch.mjs.`,
    );
  }
  if (lines.length === 0) {
    const total = [...RULES, ROUTE_CLIENT_RULE]
      .map(
        (r) =>
          `${r.id}: ${Object.values(result.counts[r.id]).reduce((a, b) => a + b, 0)} grandfathered`,
      )
      .join(", ");
    lines.push(`check-arch: ok (${total})`);
  }
  return lines.join("\n");
}

function main() {
  const result = runAll();
  if (process.argv.includes("--json")) {
    console.log(JSON.stringify(result, null, 2));
  } else {
    console.log(printReport(result));
  }
  return result.failing.length > 0 || result.stale.length > 0 ? 1 : 0;
}

if (
  process.argv[1] &&
  import.meta.url === pathToFileURL(process.argv[1]).href
) {
  process.exitCode = main();
}
