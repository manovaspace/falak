#!/usr/bin/env node
// Groups the kit look overrides that check:ui reports (plans/004, wave 2.1)
// into categories, so each category gets one fix (wave 2.2).
// A violation is a className on a kit component that restyles it. The script
// reads the class tokens of each violation and counts a violation once per
// category it touches.
//
// Usage: node scripts/classify-look-overrides.mjs [--json]
import { execFileSync } from "node:child_process";
import path from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";

const ROOT = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");

// Ordered: the first matching rule names the token's category.
const RULES = [
  ["arbitrary-selector", /^(\[|before:|after:)/],
  ["state-variant", /^(hover:|focus-visible:|focus:|active:|rtl:)/],
  [
    "touch-or-height",
    /^(min-h-1[012]|h-1[012]|size-1[012]|min-h-14|h-14|touch-target)$/,
  ],
  ["skeleton", /^falak-skeleton$/],
  [
    "typography",
    /^(text-(xs|sm|base|lg|xl)|font-|leading-|tabular-|whitespace-|text-(start|end|center)|truncate$)/,
  ],
  [
    "colour-or-shadow",
    /^(text-|bg-|border-(?!b|t|l|r|x|y|$)|ring-|fill-|stroke-|shadow)/,
  ],
  [
    "spacing",
    /^-?(p|m|px|py|pt|pb|pl|pr|mx|my|mt|mb|ml|mr|ps|pe|ms|me|gap|space)[-.]/,
  ],
  ["size", /^(h|w|min-w|max-w|min-h|max-h|size)-/],
  ["border-radius", /^(border|rounded|divide|outline)/],
  [
    "layout",
    /^(flex|grid|items-|justify-|self-|align-|shrink|grow|relative|absolute|inset|top-|bottom-|start-|end-|left-|right-|z-|block$|inline|hidden|overflow|col-|row-|order-)/,
  ],
  ["interaction", /^(cursor-|transition|duration-|ease-|pointer)/],
];

export function categoryOf(token) {
  for (const [name, re] of RULES) if (re.test(token)) return name;
  return "other";
}

export function classesOf(snippet) {
  const m = snippet.match(/className="([^"]*)"/);
  return (m ? m[1] : "").split(/\s+/).filter(Boolean);
}

export function classify(violations) {
  const byCategory = {};
  const byFile = {};
  for (const v of violations) {
    const cats = new Set(classesOf(v.snippet).map(categoryOf));
    for (const c of cats) byCategory[c] = (byCategory[c] ?? 0) + 1;
    byFile[v.file] = (byFile[v.file] ?? 0) + 1;
  }
  return {
    total: violations.length,
    files: Object.keys(byFile).length,
    byCategory: Object.fromEntries(
      Object.entries(byCategory).sort((a, b) => b[1] - a[1]),
    ),
    topFiles: Object.entries(byFile)
      .sort((a, b) => b[1] - a[1])
      .slice(0, 12)
      .map(([file, n]) => ({ file: file.replace("apps/web/src/", ""), n })),
  };
}

function main() {
  // check-ui exits 1 when an allowance is stale; its JSON is still on stdout.
  const args = [
    path.join(ROOT, "scripts/check-ui.mjs"),
    "--json",
    "--rule",
    "kit-look-override",
  ];
  const options = { cwd: ROOT, encoding: "utf8", maxBuffer: 64 * 1024 * 1024 };
  let out;
  try {
    out = execFileSync(process.execPath, args, options);
  } catch (error) {
    if (typeof error.stdout !== "string" || error.stdout === "") throw error;
    out = error.stdout;
  }
  const result = classify(JSON.parse(out));
  if (process.argv.includes("--json")) {
    console.log(JSON.stringify(result, null, 2));
    return 0;
  }
  console.log(`kit look overrides: ${result.total} in ${result.files} files`);
  for (const [cat, n] of Object.entries(result.byCategory))
    console.log(`  ${cat}: ${n}`);
  console.log("top files:");
  for (const f of result.topFiles) console.log(`  ${f.n} ${f.file}`);
  return 0;
}

if (
  process.argv[1] &&
  import.meta.url === pathToFileURL(process.argv[1]).href
) {
  process.exitCode = main();
}
