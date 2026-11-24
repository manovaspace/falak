#!/usr/bin/env node
// Machine-enforced UI rules for apps/web/src. The Biome half lives in biome.json (overrides).
// Usage: node scripts/check-ui.mjs [--json] [--rule <id>]
import fs from "node:fs";
import path from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";
import ts from "typescript";
import * as allow from "./check-ui.allow.mjs";

const ROOT = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
const WEB_SRC = path.join(ROOT, "apps/web/src");
const KIT_DIR = path.join(ROOT, "apps/web/node_modules/@manovaspace/ui");
const BIOME_JSON = path.join(ROOT, "biome.json");
const ALLOW_FILE = "scripts/check-ui.allow.mjs";
const WEB_PREFIX = "apps/web/src/";
const EXCLUDED = new Set(["lib/tokens.generated.ts", "app/tokens.css"]);
const SNIPPET_MAX = 160;
const SCANNED_EXT = new Set([".ts", ".tsx", ".css"]);

const FONT_MONO_OK_TAGS = new Set(["code", "kbd", "pre", "samp"]);
const RAW_ELEMENT_FIX = {
  button:
    "Use Button from @manovaspace/ui (variant ghost/outline/link, size icon-touch for icon-only); for a tappable list row use Row/RowList; for a choice tile SelectableOptionCard; for segments SegmentedControl/ToggleGroup; for filter chips FilterPillBar.",
  input:
    "Use Input / SearchInput / DecimalInput / AmountInput / MsisdnInput / Checkbox / Switch from @manovaspace/ui.",
  select: "Use Select or Combobox from @manovaspace/ui.",
  table: "Use Table or EntityDataTable from @manovaspace/ui.",
  textarea: "Use Textarea from @manovaspace/ui.",
};

export const RULE_IDS = [
  "arbitrary-font-size",
  "arbitrary-px",
  "inline-style",
  "raw-element",
  "hex-color",
  "font-mono",
  "kit-name-clash",
];

// Rule id -> allowlist object (arbitrary-font-size has none).
const ALLOWLISTS = {
  "arbitrary-px": allow.ARBITRARY_PX,
  "inline-style": allow.INLINE_STYLE,
  "raw-element": allow.RAW_ELEMENT,
  "hex-color": allow.HEX_COLOR,
  "font-mono": allow.FONT_MONO,
  "kit-name-clash": allow.KIT_CLASH,
};
const REQUIRES_ISSUE = new Set(["raw-element", "kit-name-clash"]);

export function fixText(rule, violation) {
  switch (rule) {
    case "arbitrary-font-size":
      return "Use the kit type scale: text-xs (12px) for captions/meta, text-sm (14px) body-small, text-base (16px). 10–11px → text-xs. If a size below text-xs is a real recurring need, open a token issue in manovaspace/design-system; do not keep an arbitrary size.";
    case "arbitrary-px":
      return "Use the spacing scale (n/4 rem: 44px → 11, 52px → 13, 220px → 55) or a kit size token; pixels bypass the scale.";
    case "inline-style":
      return "Use Tailwind utilities. Inline style is only for values computed at runtime (progress width, chart bar height); add the file to INLINE_STYLE in scripts/check-ui.allow.mjs with the reason.";
    case "raw-element":
      return RAW_ELEMENT_FIX[violation.tag];
    case "hex-color":
      return "Define the colour once as a custom property (a token) or use a kit token, then reference it with var(--name) or a theme class; never a literal colour in a rule.";
    case "font-mono":
      return "font-mono is for code. For aligned numbers use tabular-nums; for an identifier the user copies wrap it in <code>.";
    case "kit-name-clash":
      return `The kit already exports ${violation.kitName} (from @manovaspace/ui${violation.kitSubpath}). Use it; if the kit lacks behaviour you need, extend the kit (issue in manovaspace/design-system) and list this file in KIT_CLASH in scripts/check-ui.allow.mjs with the issue URL. Otherwise rename the local component or export so it does not reuse the kit name, prefixed with its domain (for example OrgWorkspaceSwitcher).`;
    default:
      throw new Error(`unknown rule ${rule}`);
  }
}

/**
 * Replaces comment characters with spaces (newlines kept) so offsets and line numbers
 * stay stable. String and template literals are skipped so `//` inside "https://" is kept.
 * Single and double quoted strings end at a newline, which keeps an apostrophe in JSX text
 * from hiding the rest of the file.
 */
export function stripComments(src, { lineComments = true } = {}) {
  const out = src.split("");
  let state = null; // null | "//" | "/*" | "'" | '"' | "`"
  let i = 0;
  while (i < src.length) {
    const c = src[i];
    const n = src[i + 1];
    if (state === "//") {
      if (c === "\n") state = null;
      else out[i] = " ";
      i++;
      continue;
    }
    if (state === "/*") {
      if (c === "*" && n === "/") {
        out[i] = " ";
        out[i + 1] = " ";
        state = null;
        i += 2;
        continue;
      }
      if (c !== "\n") out[i] = " ";
      i++;
      continue;
    }
    if (state === "'" || state === '"' || state === "`") {
      if (c === "\\") {
        i += 2;
        continue;
      }
      if (c === state || (c === "\n" && state !== "`")) state = null;
      i++;
      continue;
    }
    if (c === "/" && n === "/" && lineComments) {
      out[i] = " ";
      out[i + 1] = " ";
      state = "//";
      i += 2;
      continue;
    }
    if (c === "/" && n === "*") {
      out[i] = " ";
      out[i + 1] = " ";
      state = "/*";
      i += 2;
      continue;
    }
    if (c === "'" || c === '"' || c === "`") state = c;
    i++;
  }
  return out.join("");
}

function lineStarts(src) {
  const starts = [0];
  for (let i = 0; i < src.length; i++) if (src[i] === "\n") starts.push(i + 1);
  return starts;
}

function locate(starts, index) {
  let lo = 0;
  let hi = starts.length - 1;
  while (lo < hi) {
    const mid = (lo + hi + 1) >> 1;
    if (starts[mid] <= index) lo = mid;
    else hi = mid - 1;
  }
  return { line: lo + 1, col: index - starts[lo] + 1 };
}

/** PascalCase from a kebab/snake file basename: org-picker -> OrgPicker, Sheet -> Sheet. */
export function pascalCase(base) {
  return base
    .split(/[-_]+/)
    .filter(Boolean)
    .map((part) => part[0].toUpperCase() + part.slice(1))
    .join("");
}

/** Font-mono hits: className JSX attributes whose own element is not code, kbd, pre or samp. */
function scanFontMono(raw, stripped) {
  const sf = ts.createSourceFile(
    "check.tsx",
    raw,
    ts.ScriptTarget.Latest,
    true,
    ts.ScriptKind.TSX,
  );
  const hits = [];
  const visit = (node) => {
    if (
      ts.isJsxAttribute(node) &&
      node.name.getText(sf) === "className" &&
      node.initializer
    ) {
      const owner = node.parent.parent;
      const tagName =
        ts.isJsxOpeningElement(owner) || ts.isJsxSelfClosingElement(owner)
          ? owner.tagName.getText(sf)
          : "";
      if (!FONT_MONO_OK_TAGS.has(tagName)) {
        const start = node.initializer.getStart(sf);
        const text = stripped.slice(start, node.initializer.end);
        for (const m of text.matchAll(/(?<![\w-])font-mono(?![\w-])/g)) {
          hits.push({ index: start + m.index });
        }
      }
    }
    ts.forEachChild(node, visit);
  };
  visit(sf);
  return hits;
}

/**
 * True when the value at index sits in a custom-property declaration (`--name: <value>;`),
 * the only place a literal colour is a token definition. Ordinary properties and var()
 * fallbacks in rules are not. Comments are already blanked in stripped.
 */
function isCustomPropertyValue(stripped, index) {
  const start =
    Math.max(
      stripped.lastIndexOf(";", index - 1),
      stripped.lastIndexOf("{", index - 1),
      stripped.lastIndexOf("}", index - 1),
    ) + 1;
  return /^\s*--[\w-]+\s*:/.test(stripped.slice(start, index));
}

/**
 * Scans one source file (path relative to apps/web/src) and returns violations
 * { rule, file, line, col, snippet, tag? } before allowlist evaluation.
 */
export function scanSource(relPath, raw) {
  const ext = path.posix.extname(relPath);
  const isTsx = ext === ".tsx";
  const isTs = ext === ".ts" || isTsx;
  const isCss = ext === ".css";
  const stripped = stripComments(raw, { lineComments: !isCss });
  const starts = lineStarts(raw);
  const rawLines = raw.split("\n");
  const found = []; // { rule, index, tag? }

  if (isTs) {
    for (const m of stripped.matchAll(
      /(?<![\w-])text-\[(\d*\.?\d+)(px|rem|em)\]/g,
    )) {
      found.push({ rule: "arbitrary-font-size", index: m.index });
    }
    for (const m of stripped.matchAll(
      /(?<![\w.-])(-?[a-z][\w.-]*)-\[-?\d*\.?\d+px\]/g,
    )) {
      if (m[1] === "text") continue; // covered by arbitrary-font-size
      found.push({ rule: "arbitrary-px", index: m.index });
    }
  }
  if (isTsx) {
    for (const m of stripped.matchAll(/(?<![\w-])style\s*=\s*\{\s*\{/g)) {
      found.push({ rule: "inline-style", index: m.index });
    }
    for (const m of stripped.matchAll(
      /<(button|input|select|table|textarea)(?=[\s/>])/g,
    )) {
      found.push({ rule: "raw-element", index: m.index, tag: m[1] });
    }
    for (const hit of scanFontMono(raw, stripped))
      found.push({ rule: "font-mono", index: hit.index });
  }
  if (isTs || isCss) {
    const hex =
      /(?<![\w&./-])#(?:[0-9a-fA-F]{8}|[0-9a-fA-F]{6}|[0-9a-fA-F]{4}|[0-9a-fA-F]{3})(?![\w-])/g;
    for (const m of stripped.matchAll(hex)) {
      if (isCss && isCustomPropertyValue(stripped, m.index)) continue;
      found.push({ rule: "hex-color", index: m.index });
    }
  }

  return found.map(({ rule, index, tag }) => {
    const { line, col } = locate(starts, index);
    return {
      rule,
      file: relPath,
      line,
      col,
      snippet: (rawLines[line - 1] ?? "").trim().slice(0, SNIPPET_MAX),
      tag,
    };
  });
}

const KIT_EXPORT_DECL =
  /export\s+(?:default\s+)?(?:async\s+)?(?:function\*?|class|const|let|var)\s+([A-Z][A-Za-z0-9]*)/g;
const KIT_EXPORT_LIST = /export\s*\{([^}]*)\}/g;

/**
 * Kit component clashes, one finding per kit name per file.
 * - Filename rule: a .tsx under components/ or modules/ whose PascalCase basename is a kit export,
 *   at its declaration (or first mention).
 * - Export rule: every .ts/.tsx file the scanner visits; a top-level `export` declaration or
 *   `export { ... }` specifier whose exported name (the `as` alias when present) is a kit export.
 *   Reported at the declaration keyword or at the specifier.
 * A name reported by the filename rule is not reported again by the export rule.
 */
export function scanKitClash(relPath, raw, kitExports) {
  const ext = path.posix.extname(relPath);
  if (ext !== ".ts" && ext !== ".tsx") return [];
  const stripped = stripComments(raw);
  const starts = lineStarts(raw);
  const rawLines = raw.split("\n");
  const found = [];
  const reported = new Set();
  const report = (name, index) => {
    const { line, col } = locate(starts, index);
    found.push({
      rule: "kit-name-clash",
      file: relPath,
      line,
      col,
      snippet: (rawLines[line - 1] ?? "").trim().slice(0, SNIPPET_MAX),
      kitName: name,
      kitSubpath: kitExports.get(name),
    });
    reported.add(name);
  };

  if (ext === ".tsx") {
    const isComponentPath =
      relPath.startsWith("components/") || relPath.startsWith("modules/");
    const name = pascalCase(path.posix.basename(relPath, ".tsx"));
    if (
      isComponentPath &&
      /^[A-Z][A-Za-z0-9]*$/.test(name) &&
      kitExports.has(name)
    ) {
      const decl = new RegExp(
        `(?:export\\s+(?:default\\s+)?)?(?:async\\s+)?(?:function\\*?|class|const|let|var|type|interface|enum)\\s+${name}\\b`,
      );
      const reexport = new RegExp(`export\\s*\\{[^}]*\\b${name}\\b`);
      const word = new RegExp(`\\b${name}\\b`);
      const match =
        decl.exec(stripped) ?? reexport.exec(stripped) ?? word.exec(stripped);
      report(name, match ? match.index : 0);
    }
  }

  for (const m of stripped.matchAll(KIT_EXPORT_DECL)) {
    const name = m[1];
    if (!kitExports.has(name) || reported.has(name)) continue;
    report(name, m.index);
  }

  for (const list of stripped.matchAll(KIT_EXPORT_LIST)) {
    const bodyStart = list.index + list[0].indexOf("{") + 1;
    for (const spec of list[1].matchAll(/[^,]+/g)) {
      const text = spec[0];
      const body = text.trimStart();
      const specIndex = bodyStart + spec.index + (text.length - body.length);
      const parts = body
        .trim()
        .replace(/^type\s+/, "")
        .split(/\s+as\s+/);
      const exported = (parts[1] ?? parts[0]).trim();
      if (!kitExports.has(exported) || reported.has(exported)) continue;
      report(exported, specIndex);
    }
  }

  return found;
}

/**
 * Reads the public value and type export names of @manovaspace/ui from its package.json
 * `exports` (every subpath whose `types` entry is a .d.ts). Returns Map<name, subpath>,
 * where subpath is "" for the root and "/icons" style for other subpaths. The first subpath
 * that exports a name wins (root first).
 */
export function readKitExports(kitDir = KIT_DIR) {
  const pkg = JSON.parse(
    fs.readFileSync(path.join(kitDir, "package.json"), "utf8"),
  );
  const entries = [];
  for (const [key, spec] of Object.entries(pkg.exports ?? {})) {
    if (!spec || typeof spec !== "object" || typeof spec.types !== "string")
      continue;
    if (!spec.types.endsWith(".d.ts")) continue;
    const file = path.resolve(kitDir, spec.types);
    if (!fs.existsSync(file))
      throw new Error(`kit types file missing for ${key}: ${file}`);
    entries.push({ subpath: key === "." ? "" : key.replace(/^\./, ""), file });
  }
  const program = ts.createProgram(
    entries.map((e) => e.file),
    {
      noEmit: true,
      skipLibCheck: true,
      types: [],
      module: ts.ModuleKind.ESNext,
      moduleResolution: ts.ModuleResolutionKind.Bundler,
      target: ts.ScriptTarget.ES2022,
    },
  );
  const checker = program.getTypeChecker();
  const names = new Map();
  for (const entry of entries) {
    const sf = program.getSourceFile(entry.file);
    if (!sf) throw new Error(`kit types file not in program: ${entry.file}`);
    const moduleSymbol = checker.getSymbolAtLocation(sf);
    if (!moduleSymbol)
      throw new Error(`no module symbol for kit types file: ${entry.file}`);
    for (const exp of checker.getExportsOfModule(moduleSymbol)) {
      const name = exp.getName();
      if (!/^[A-Z]/.test(name) || name.endsWith("Props")) continue;
      if (!names.has(name)) names.set(name, entry.subpath);
    }
  }
  return names;
}

/** Every scanned file under srcDir as a posix path relative to srcDir. */
export function collectSourceFiles(srcDir = WEB_SRC) {
  const out = [];
  const walk = (dir) => {
    for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
      const full = path.join(dir, entry.name);
      if (entry.isDirectory()) {
        if (entry.name === "node_modules") continue;
        walk(full);
        continue;
      }
      if (!SCANNED_EXT.has(path.extname(entry.name))) continue;
      if (/\.test\.(ts|tsx)$/.test(entry.name)) continue;
      const rel = path.relative(srcDir, full).split(path.sep).join("/");
      if (EXCLUDED.has(rel)) continue;
      out.push(rel);
    }
  };
  walk(srcDir);
  return out.sort();
}

function entryProblems(rule, entry) {
  if (!entry || typeof entry !== "object")
    return ["entry must be { count, reason, issue? }"];
  const problems = [];
  if (!Number.isInteger(entry.count) || entry.count < 1)
    problems.push("count must be an integer >= 1");
  if (typeof entry.reason !== "string" || entry.reason.trim() === "")
    problems.push("reason is required");
  if (
    REQUIRES_ISSUE.has(rule) &&
    (typeof entry.issue !== "string" ||
      !/^https:\/\/github\.com\/[^/]+\/[^/]+\/issues\/\d+$/.test(entry.issue))
  ) {
    problems.push(`issue (GitHub issue URL) is required for ${rule}`);
  }
  return problems;
}

/**
 * Applies one rule's allowlist. Returns { failing, allowed, errors } where failing are the
 * violations to print, allowed is the count of accepted violations and errors are allowlist
 * problems (invalid, stale, or pointing at a file that is not scanned).
 */
export function evaluateAllowlist(rule, violations, allowMap, scannedFiles) {
  const failing = [];
  const errors = [];
  let allowed = 0;
  const byFile = new Map();
  for (const v of violations) {
    if (!byFile.has(v.file)) byFile.set(v.file, []);
    byFile.get(v.file).push(v);
  }
  const files = new Set([...byFile.keys(), ...Object.keys(allowMap)]);
  for (const file of [...files].sort()) {
    const list = byFile.get(file) ?? [];
    const n = list.length;
    const has = Object.hasOwn(allowMap, file);
    if (!has) {
      failing.push(...list);
      continue;
    }
    const entry = allowMap[file];
    if (!scannedFiles.has(file)) {
      errors.push({
        rule,
        where: WEB_PREFIX + file,
        message:
          "allowlist entry for a file that is not scanned; remove the entry",
      });
      failing.push(...list);
      continue;
    }
    const problems = entryProblems(rule, entry);
    if (problems.length > 0) {
      for (const p of problems)
        errors.push({
          rule,
          where: WEB_PREFIX + file,
          message: `invalid allowlist entry: ${p}`,
        });
      failing.push(...list);
      continue;
    }
    if (n > entry.count) {
      failing.push(...list);
      continue;
    }
    if (n < entry.count) {
      errors.push({
        rule,
        where: WEB_PREFIX + file,
        message: `stale allowlist: lower count to ${n} or remove the entry`,
      });
    }
    allowed += n;
  }
  return { failing, allowed, errors };
}

/** Biome noTailwindArbitraryValue allowedClasses must equal BIOME_ARBITRARY_ALLOWED keys. */
export function biomeAllowlistErrors(biomeConfig, biomeAllowed) {
  const where =
    "biome.json overrides[].linter.rules.nursery.noTailwindArbitraryValue.options.allowedClasses";
  let classes = null;
  for (const override of biomeConfig.overrides ?? []) {
    const options =
      override?.linter?.rules?.nursery?.noTailwindArbitraryValue?.options;
    if (options) {
      classes = options.allowedClasses ?? [];
      break;
    }
  }
  if (classes === null)
    return [
      {
        rule: "biome-allow-sync",
        where: "biome.json",
        message: `missing ${where}`,
      },
    ];
  const errors = [];
  const biomeSet = new Set(classes);
  const allowSet = new Set(Object.keys(biomeAllowed));
  if (biomeSet.size !== classes.length) {
    errors.push({
      rule: "biome-allow-sync",
      where: "biome.json",
      message: `${where} has duplicates`,
    });
  }
  const missingInBiome = [...allowSet].filter((c) => !biomeSet.has(c));
  const missingInAllow = [...biomeSet].filter((c) => !allowSet.has(c));
  if (missingInBiome.length > 0 || missingInAllow.length > 0) {
    errors.push({
      rule: "biome-allow-sync",
      where: "biome.json",
      message:
        `${where} differs from BIOME_ARBITRARY_ALLOWED in ${ALLOW_FILE}` +
        ` (missing in biome.json: ${JSON.stringify(missingInBiome)};` +
        ` missing in ${ALLOW_FILE}: ${JSON.stringify(missingInAllow)}).` +
        ` Sync both lists to the same set of classes.`,
    });
  }
  for (const [cls, reason] of Object.entries(biomeAllowed)) {
    if (typeof reason !== "string" || reason.trim() === "") {
      errors.push({
        rule: "biome-allow-sync",
        where: ALLOW_FILE,
        message: `BIOME_ARBITRARY_ALLOWED["${cls}"] needs a reason`,
      });
    }
  }
  return errors;
}

function runAll({ rule: only, scope = RULE_IDS } = {}) {
  const kitExports = readKitExports();
  const files = collectSourceFiles();
  const scannedFiles = new Set(files);
  const violations = [];
  for (const rel of files) {
    const raw = fs.readFileSync(path.join(WEB_SRC, rel), "utf8");
    violations.push(...scanSource(rel, raw));
    violations.push(...scanKitClash(rel, raw, kitExports));
  }
  const rules = only ? [only] : scope;
  const inScope = violations.filter((v) => rules.includes(v.rule));
  const failing = [];
  const errors = [];
  const allowedByRule = new Map();
  for (const rule of rules) {
    const own = inScope.filter((v) => v.rule === rule);
    if (!ALLOWLISTS[rule]) {
      failing.push(...own);
      allowedByRule.set(rule, 0);
      continue;
    }
    const result = evaluateAllowlist(rule, own, ALLOWLISTS[rule], scannedFiles);
    failing.push(...result.failing);
    errors.push(...result.errors);
    allowedByRule.set(rule, result.allowed);
  }
  errors.push(
    ...biomeAllowlistErrors(
      JSON.parse(fs.readFileSync(BIOME_JSON, "utf8")),
      allow.BIOME_ARBITRARY_ALLOWED,
    ),
  );
  return { rules, inScope, failing, errors, allowedByRule };
}

function sortViolations(list) {
  return [...list].sort(
    (a, b) => a.file.localeCompare(b.file) || a.line - b.line || a.col - b.col,
  );
}

function printReport({ rules, failing, errors, allowedByRule, inScope }) {
  const lines = [];
  for (const rule of rules) {
    const bad = sortViolations(failing.filter((v) => v.rule === rule));
    if (bad.length === 0) continue;
    for (const v of bad) {
      lines.push(
        `${WEB_PREFIX}${v.file}:${v.line}:${v.col}  ${rule}  ${v.snippet}`,
      );
    }
    const fixes = [...new Set(bad.map((v) => fixText(rule, v)))];
    for (const fix of fixes) lines.push(`  fix (${rule}): ${fix}`);
    lines.push("");
  }
  if (errors.length > 0) {
    for (const e of errors) lines.push(`${e.where}  ${e.rule}  ${e.message}`);
    lines.push("");
  }
  lines.push("summary:");
  for (const rule of rules) {
    const total = inScope.filter((v) => v.rule === rule).length;
    const allowed = allowedByRule.get(rule) ?? 0;
    lines.push(`  ${rule}: ${total} violations (${allowed} allowed)`);
  }
  if (errors.length > 0)
    lines.push(`  allowlist/config: ${errors.length} errors`);
  lines.push("");
  lines.push(
    failing.length === 0 && errors.length === 0
      ? "check-ui: ok"
      : "check-ui: failed",
  );
  return lines.join("\n");
}

function parseArgs(argv) {
  const opts = { json: false, rule: undefined };
  for (let i = 0; i < argv.length; i++) {
    const a = argv[i];
    if (a === "--json") opts.json = true;
    else if (a === "--rule") opts.rule = argv[++i];
    else if (a.startsWith("--rule=")) opts.rule = a.slice("--rule=".length);
    else throw new Error(`unknown argument: ${a}`);
  }
  if (opts.rule !== undefined && !RULE_IDS.includes(opts.rule)) {
    throw new Error(
      `unknown rule: ${opts.rule} (known: ${RULE_IDS.join(", ")})`,
    );
  }
  return opts;
}

export function main(argv = process.argv.slice(2)) {
  let opts;
  try {
    opts = parseArgs(argv);
  } catch (err) {
    console.error(`check-ui: ${err.message}`);
    return 2;
  }
  const result = runAll({ rule: opts.rule });
  if (opts.json) {
    const out = sortViolations(result.inScope).map(
      ({ rule, file, line, col, snippet }) => ({
        rule,
        file: `${WEB_PREFIX}${file}`,
        line,
        col,
        snippet,
      }),
    );
    console.log(JSON.stringify(out, null, 2));
  } else {
    console.log(printReport(result));
  }
  return result.failing.length > 0 || result.errors.length > 0 ? 1 : 0;
}

if (
  process.argv[1] &&
  import.meta.url === pathToFileURL(process.argv[1]).href
) {
  process.exitCode = main();
}
