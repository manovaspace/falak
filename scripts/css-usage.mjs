#!/usr/bin/env node
// Class usage for apps/web/src/app/globals.css (plans/004, wave 1.5, issue #929).
// A class is live when its exact name is a whole token in a string or template literal of
// apps/web/src (tests excluded), apps/storybook, packages, or the built UI kit, or when a
// dynamic template prefix matches it. Raw text in packages/**, in the kit and in CSS or other
// text files of those roots counts too, so a mention in any non-test file keeps the class.
// Usage: node scripts/css-usage.mjs [--json | --unused | --check]
import fs from "node:fs";
import path from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";

export const ROOT = path.resolve(
  path.dirname(fileURLToPath(import.meta.url)),
  "..",
);
export const CSS_FILE = "apps/web/src/app/globals.css";
export const KIT_DIST = "apps/web/node_modules/@manovaspace/ui/dist";

// Classes with no reference that must stay. Shrink-only: an entry fails once the class is
// referenced again or removed from the CSS, and every entry needs a reason. Each entry below
// is read as text by a test (the test checks globals.css, so the selector must stay).
export const UNUSED_ALLOW = {
  "action-card":
    "Pinned selector .action-card:hover in apps/web/src/app/reduced-motion.test.ts",
  "action-card__arrow":
    'Pinned selectors .action-card__arrow { and html[dir="rtl"] .action-card__arrow in apps/web/src/components/ListComponentsLocale.test.ts',
  "action-card__copy":
    "Pinned selectors .action-card--brand .action-card__copy in apps/web/src/app/action-card.test.ts",
  "action-card__count-label":
    "Pinned selector .action-card--brand .action-card__count-label in apps/web/src/app/action-card.test.ts",
  "action-card__count-value":
    "Pinned selector .action-card--brand .action-card__count-value in apps/web/src/app/action-card.test.ts",
  "action-grid":
    "Pinned selector .action-grid { in apps/web/src/components/ListComponentsLocale.test.ts",
  "activity-row":
    "Pinned selector .activity-row { in apps/web/src/components/ListComponentsLocale.test.ts",
  "activity-row__arrow":
    'Pinned selector html[dir="rtl"] .activity-row__arrow in apps/web/src/components/ListComponentsLocale.test.ts',
  "dialog-backdrop":
    "Pinned selector .dialog-backdrop in the reduced-motion block of apps/web/src/app/reduced-motion.test.ts",
  "entity-card":
    'Pinned selectors .entity-card { and .entity-card > [data-icon="chevron"] { in apps/web/src/components/ListComponentsLocale.test.ts and apps/web/src/features/inventory/InventoryPage.test.ts',
  toolbar:
    "Pinned selector .toolbar .search-field { in apps/web/src/components/ui.test.ts",
};

// Folder names that are never scanned: dependencies, VCS data, and build or cache output.
// Build output repeats the source classes (storybook-static holds the compiled globals.css),
// so reading it would count every class as referenced. The UI kit dist is the one build
// output that is read on purpose; collectSources walks it directly, not through this set.
const SKIP_DIRS = new Set([
  "node_modules",
  ".git",
  ".next",
  "storybook-static",
  "dist",
  "build",
  "out",
  "coverage",
  ".ui-gallery",
  ".turbo",
]);
const JS_EXT = new Set([".ts", ".tsx", ".js", ".jsx", ".mjs", ".cjs"]);
const RAW_EXT = new Set([
  ".css",
  ".md",
  ".mdx",
  ".html",
  ".htm",
  ".json",
  ".svg",
  ".txt",
  ".yml",
  ".yaml",
  ".xml",
]);
const TEST_FILE = /\.(test|spec)\.[cm]?[jt]sx?$/;
const TOKEN = /[A-Za-z0-9_-]+/g;
const RUN_TAIL = /[A-Za-z0-9_-]+$/;
// Words after which a slash starts a regular expression, not a division.
const REGEX_AFTER_WORD = new Set([
  "return",
  "typeof",
  "case",
  "do",
  "else",
  "in",
  "of",
  "new",
  "delete",
  "void",
  "throw",
  "yield",
  "await",
]);
const REGEX_AFTER_CHAR = "(,=:[!&|?{};+-*%<>~^";
const LOGICAL_PSEUDO = /:(not|is|where|has)$/;
const SKIP_AT_RULES = new Set([
  "keyframes",
  "-webkit-keyframes",
  "font-face",
  "theme",
  "property",
  "custom-variant",
  "import",
  "source",
  "charset",
]);

// Replaces CSS comments with spaces so that offsets and line numbers stay stable.
export function blankComments(src) {
  const out = src.split("");
  let i = 0;
  let quote = null;
  while (i < src.length) {
    const c = src[i];
    if (quote) {
      if (c === "\\") i++;
      else if (c === quote) quote = null;
      i++;
      continue;
    }
    if (c === '"' || c === "'") {
      quote = c;
      i++;
      continue;
    }
    if (c === "/" && src[i + 1] === "*") {
      const end = src.indexOf("*/", i + 2);
      const stop = end < 0 ? src.length : end + 2;
      for (let j = i; j < stop; j++) if (out[j] !== "\n") out[j] = " ";
      i = stop;
      continue;
    }
    i++;
  }
  return out.join("");
}

// Builds a tree of blocks. Each node has the prelude text before its `{`, the line of the
// prelude, and the offsets of its `{` and `}`. Declarations are skipped.
export function parseCss(src) {
  const text = blankComments(src);
  const root = { prelude: "", children: [], parent: null, open: -1, close: -1 };
  const stack = [root];
  let stmt = 0;
  let quote = null;
  for (let i = 0; i < text.length; i++) {
    const c = text[i];
    if (quote) {
      if (c === "\\") i++;
      else if (c === quote) quote = null;
      continue;
    }
    if (c === '"' || c === "'") {
      quote = c;
    } else if (c === "{") {
      const top = stack[stack.length - 1];
      const raw = text.slice(stmt, i);
      const node = {
        prelude: raw.trim(),
        start: stmt + (raw.length - raw.trimStart().length),
        line: lineOf(text, stmt + (raw.length - raw.trimStart().length)),
        parent: top,
        open: i,
        close: -1,
        children: [],
      };
      top.children.push(node);
      stack.push(node);
      stmt = i + 1;
    } else if (c === "}") {
      const node = stack.pop();
      if (node.parent === null) throw new Error(`unbalanced } at offset ${i}`);
      node.close = i;
      stmt = i + 1;
    } else if (c === ";") {
      stmt = i + 1;
    }
  }
  if (stack.length !== 1) throw new Error("unclosed block at end of CSS");
  return root;
}

function lineOf(text, index) {
  let line = 1;
  for (let i = 0; i < index; i++) if (text[i] === "\n") line++;
  return line;
}

// Splits on a separator that is not inside parentheses, brackets or quotes.
export function splitTopLevel(text, sep) {
  const parts = [];
  let depth = 0;
  let quote = null;
  let last = 0;
  for (let i = 0; i < text.length; i++) {
    const c = text[i];
    if (quote) {
      if (c === "\\") i++;
      else if (c === quote) quote = null;
      continue;
    }
    if (c === '"' || c === "'") quote = c;
    else if (c === "(" || c === "[") depth++;
    else if (c === ")" || c === "]") depth--;
    else if (c === sep && depth === 0) {
      parts.push(text.slice(last, i));
      last = i + 1;
    }
  }
  parts.push(text.slice(last));
  return parts;
}

// Class selectors in one selector. A class inside :not(), :is(), :where() or :has() is
// flagged, because removing it can change which elements the rule matches.
export function selectorClasses(selector) {
  const out = [];
  const parens = [];
  let brackets = 0;
  let quote = null;
  for (let i = 0; i < selector.length; i++) {
    const c = selector[i];
    if (quote) {
      if (c === "\\") i++;
      else if (c === quote) quote = null;
      continue;
    }
    if (c === '"' || c === "'") quote = c;
    else if (c === "[") brackets++;
    else if (c === "]") brackets--;
    else if (brackets > 0) continue;
    else if (c === "(") {
      const logical = LOGICAL_PSEUDO.test(selector.slice(0, i));
      parens.push(logical || parens.some(Boolean));
    } else if (c === ")") parens.pop();
    else if (c === ".") {
      const m = /^[A-Za-z_-][A-Za-z0-9_-]*/.exec(selector.slice(i + 1));
      if (m) {
        out.push({ cls: m[0], inPseudo: parens.some(Boolean) });
        i += m[0].length;
      }
    }
  }
  return out;
}

// Every class defined by a rule in the CSS, with its line. An @utility name counts as a
// class, because Tailwind generates it for className use.
export function collectClassDefs(css) {
  const defs = [];
  const visit = (node) => {
    for (const child of node.children) {
      const p = child.prelude;
      if (p.startsWith("@")) {
        const name = /^@([\w-]+)/.exec(p)?.[1] ?? "";
        if (SKIP_AT_RULES.has(name)) continue;
        if (name === "utility") {
          const cls = /^@utility\s+([A-Za-z_-][\w-]*)/.exec(p)?.[1];
          if (cls) defs.push({ cls, line: child.line, inPseudo: false });
        }
        visit(child);
        continue;
      }
      for (const selector of splitTopLevel(p, ",")) {
        for (const { cls, inPseudo } of selectorClasses(selector)) {
          defs.push({ cls, line: child.line, inPseudo });
        }
      }
      visit(child);
    }
  };
  visit(parseCss(css));
  return defs;
}

function addCount(map, key, rel) {
  const entry = map.get(key) ?? { count: 0, folders: new Set() };
  entry.count++;
  entry.folders.add(rel);
  map.set(key, entry);
}

function countTokens(text, rel, map) {
  for (const m of text.matchAll(TOKEN)) addCount(map, m[0], rel);
}

// Lexes JavaScript or TypeScript just enough to find string and template literal contents.
// Comments and regular expressions are skipped. Each segment has a kind: "str" for a
// quoted string (with `concat` when it sits next to a "+"), "tpl-only" for a template
// with no substitution, "tpl-head" / "tpl-mid" / "tpl-tail" for the chunks around `${`.
export function scanJs(src) {
  const segments = [];
  const tplDepths = [];
  const n = src.length;
  let depth = 0;
  let i = 0;
  let prev = "";

  const readChunk = (from) => {
    let j = from;
    let text = "";
    while (j < n) {
      const c = src[j];
      if (c === "\\") {
        text += src.slice(j, j + 2);
        j += 2;
        continue;
      }
      if (c === "`") return { text, end: j + 1, next: "`" };
      if (c === "$" && src[j + 1] === "{") {
        return { text, end: j + 2, next: "${" };
      }
      text += c;
      j++;
    }
    return { text, end: n, next: "" };
  };

  while (i < n) {
    const c = src[i];
    const d = src[i + 1];
    if (c === "/" && d === "/") {
      while (i < n && src[i] !== "\n") i++;
      continue;
    }
    if (c === "/" && d === "*") {
      const end = src.indexOf("*/", i + 2);
      i = end < 0 ? n : end + 2;
      continue;
    }
    if (c === '"' || c === "'") {
      let j = i + 1;
      let text = "";
      while (j < n && src[j] !== c && src[j] !== "\n") {
        if (src[j] === "\\") {
          text += src.slice(j, j + 2);
          j += 2;
        } else {
          text += src[j];
          j++;
        }
      }
      const concat = prev === "+" || /^\s*\+/.test(src.slice(j + 1, j + 40));
      segments.push({ kind: "str", text, concat });
      prev = "str";
      i = j + 1;
      continue;
    }
    if (c === "`") {
      const r = readChunk(i + 1);
      if (r.next === "${") {
        segments.push({ kind: "tpl-head", text: r.text });
        tplDepths.push(depth);
      } else {
        segments.push({ kind: "tpl-only", text: r.text });
      }
      prev = "str";
      i = r.end;
      continue;
    }
    if (c === "{") {
      depth++;
    } else if (c === "}") {
      if (tplDepths.length && tplDepths[tplDepths.length - 1] === depth) {
        tplDepths.pop();
        const r = readChunk(i + 1);
        if (r.next === "${") {
          segments.push({ kind: "tpl-mid", text: r.text });
          tplDepths.push(depth);
          prev = "(";
        } else {
          segments.push({ kind: "tpl-tail", text: r.text });
          prev = "str";
        }
        i = r.end;
        continue;
      }
      depth--;
    }
    if (c === "/") {
      const regex =
        prev === "" ||
        REGEX_AFTER_CHAR.includes(prev) ||
        REGEX_AFTER_WORD.has(prev);
      if (regex) {
        let j = i + 1;
        let inClass = false;
        while (j < n && src[j] !== "\n") {
          const ch = src[j];
          if (ch === "\\") j += 2;
          else if (inClass) {
            if (ch === "]") inClass = false;
            j++;
          } else if (ch === "[") {
            inClass = true;
            j++;
          } else if (ch === "/") break;
          else j++;
        }
        i = j + 1;
        prev = "str";
        continue;
      }
    }
    if (/\s/.test(c)) {
      i++;
      continue;
    }
    if (/[A-Za-z0-9_$]/.test(c)) {
      let j = i + 1;
      while (j < n && /[A-Za-z0-9_$]/.test(src[j])) j++;
      prev = src.slice(i, j);
      i = j;
      continue;
    }
    prev = c;
    i++;
  }
  return segments;
}

// Reference maps for one source file: exact tokens and dynamic prefixes.
// A token in a JS string literal or template chunk is exact. The trailing token of a
// chunk that runs into `${` is a prefix, and so is a concatenated string such as
// "item-avatar--" + tone. Raw text has no code structure, so there a token that runs into
// `${` or ends with "-" counts as a prefix. Suffixes are not modelled: `${id}-listbox` is
// common in ids, and no class name in the product is built that way.
export function scanReferences(text, mode) {
  const exact = new Map();
  const prefixes = new Map();
  const rel = "";
  if (mode === "raw") {
    for (const m of text.matchAll(TOKEN)) {
      addCount(exact, m[0], rel);
      const after = text.slice(
        m.index + m[0].length,
        m.index + m[0].length + 2,
      );
      if (after === "${" || m[0].endsWith("-")) {
        addCount(prefixes, m[0], rel);
      }
    }
    return { exact, prefixes };
  }
  for (const seg of scanJs(text)) {
    countTokens(seg.text, rel, exact);
    if (seg.kind === "str" && seg.concat) {
      const t = RUN_TAIL.exec(seg.text)?.[0];
      if (t) addCount(prefixes, t, rel);
    }
    if (seg.kind === "tpl-head" || seg.kind === "tpl-mid") {
      const t = RUN_TAIL.exec(seg.text)?.[0];
      if (t) addCount(prefixes, t, rel);
    }
  }
  return { exact, prefixes };
}

function mergeInto(target, source, rel) {
  for (const [key, entry] of source) {
    const t = target.get(key) ?? { count: 0, folders: new Set() };
    t.count += entry.count;
    t.folders.add(rel);
    target.set(key, t);
  }
}

// Usage for every class defined in the CSS. `sources` is a list of
// { rel, text, mode } where mode is "js" or "raw". `rel` is the file path from ROOT.
export function computeUsage({ css, sources }) {
  const byClass = new Map();
  for (const def of collectClassDefs(css)) {
    const row = byClass.get(def.cls) ?? {
      cls: def.cls,
      lines: [],
      inPseudo: false,
      refs: 0,
      dynamic: 0,
      folders: new Set(),
    };
    row.lines.push(def.line);
    row.inPseudo ||= def.inPseudo;
    byClass.set(def.cls, row);
  }

  const exact = new Map();
  const prefixes = new Map();
  for (const src of sources) {
    const refs = scanReferences(src.text, src.mode);
    mergeInto(exact, refs.exact, src.rel);
    mergeInto(prefixes, refs.prefixes, src.rel);
  }

  for (const row of byClass.values()) {
    const hit = exact.get(row.cls);
    if (hit) {
      row.refs += hit.count;
      for (const f of hit.folders) row.folders.add(path.posix.dirname(f));
    }
    for (const [p, v] of prefixes) {
      if (!p || !row.cls.startsWith(p)) continue;
      row.refs += v.count;
      row.dynamic += v.count;
      for (const f of v.folders) row.folders.add(path.posix.dirname(f));
    }
  }
  return [...byClass.values()]
    .map((row) => ({ ...row, folders: [...row.folders].sort() }))
    .sort((a, b) => (a.cls < b.cls ? -1 : a.cls > b.cls ? 1 : 0));
}

function walk(dir, visit) {
  if (!fs.existsSync(dir)) return;
  for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
    if (entry.isDirectory()) {
      if (!SKIP_DIRS.has(entry.name)) walk(path.join(dir, entry.name), visit);
    } else if (entry.isFile()) {
      visit(path.join(dir, entry.name));
    }
  }
}

// Reads the source files that count as references. The scope is apps/web/src (tests and
// globals.css left out), apps/storybook and packages.
export function collectSources(root = ROOT) {
  const sources = [];
  const add = (abs, { skipTests }) => {
    const rel = path.relative(root, abs).split(path.sep).join("/");
    if (rel === CSS_FILE) return;
    const ext = path.extname(abs);
    if (skipTests && TEST_FILE.test(abs)) return;
    if (JS_EXT.has(ext) && !rel.startsWith("packages/")) {
      sources.push({ rel, mode: "js", text: fs.readFileSync(abs, "utf8") });
    } else if (RAW_EXT.has(ext) || JS_EXT.has(ext)) {
      sources.push({ rel, mode: "raw", text: fs.readFileSync(abs, "utf8") });
    }
  };
  walk(path.join(root, "apps/web/src"), (f) => add(f, { skipTests: true }));
  walk(path.join(root, "apps/storybook"), (f) => add(f, { skipTests: false }));
  walk(path.join(root, "packages"), (f) => add(f, { skipTests: false }));
  // The UI kit renders DOM classes that product CSS styles (for example ui-row, ui-row-list),
  // so its built output counts. Source maps are skipped; they repeat the source text.
  walk(path.join(root, KIT_DIST), (f) => {
    if (f.endsWith(".map")) return;
    const rel = path.relative(root, f).split(path.sep).join("/");
    const ext = path.extname(f);
    if (JS_EXT.has(ext))
      sources.push({ rel, mode: "js", text: fs.readFileSync(f, "utf8") });
    else if (RAW_EXT.has(ext))
      sources.push({ rel, mode: "raw", text: fs.readFileSync(f, "utf8") });
  });
  return sources;
}

// Shrink-only check. Fails on an unreferenced class with no allowance, on an allowance that
// is no longer needed (referenced now, or no longer defined), and on an allowance with no
// reason.
export function checkUsage(rows, allow = UNUSED_ALLOW) {
  const byClass = new Map(rows.map((r) => [r.cls, r]));
  const failing = [];
  const stale = [];
  for (const row of rows) {
    if (row.refs === 0 && !Object.hasOwn(allow, row.cls)) failing.push(row);
  }
  for (const [cls, reason] of Object.entries(allow)) {
    const row = byClass.get(cls);
    if (!row) stale.push({ cls, why: "not defined in globals.css" });
    else if (row.refs > 0)
      stale.push({ cls, why: `now referenced (${row.refs})` });
    if (!String(reason ?? "").trim())
      stale.push({ cls, why: "no reason given" });
  }
  return { failing, stale, total: rows.length };
}

export function printCheck(result) {
  const lines = [];
  for (const row of result.failing) {
    lines.push(
      `${CSS_FILE}:${row.lines[0]}: .${row.cls} has no reference in apps/web/src, apps/storybook or packages. Delete the rule for .${row.cls}. If the class is used elsewhere, add .${row.cls} to UNUSED_ALLOW in scripts/css-usage.mjs and give a reason.`,
    );
  }
  for (const s of result.stale) {
    lines.push(
      `scripts/css-usage.mjs: The UNUSED_ALLOW entry for .${s.cls} is stale: ${s.why}. Remove the entry.`,
    );
  }
  if (lines.length === 0) {
    lines.push(
      `css-usage: ok. ${result.total} classes in globals.css. ${Object.keys(UNUSED_ALLOW).length} unreferenced classes are allowed by UNUSED_ALLOW.`,
    );
  }
  return lines.join("\n");
}

function folderLabel(folders) {
  if (folders.length <= 3) return folders.join(",");
  return `${folders.slice(0, 3).join(",")} +${folders.length - 3}`;
}

export function printTable(rows) {
  const width = Math.max(5, ...rows.map((r) => r.cls.length + 1));
  const lines = [`${"class".padEnd(width)}  refs  folders`];
  for (const r of rows) {
    const refs = r.dynamic ? `${r.refs}*` : String(r.refs);
    lines.push(
      `${`.${r.cls}`.padEnd(width)}  ${refs.padStart(4)}  ${folderLabel(r.folders)}`,
    );
  }
  return lines.join("\n");
}

export function main(argv = process.argv.slice(2), { root = ROOT } = {}) {
  const css = fs.readFileSync(path.join(root, CSS_FILE), "utf8");
  const rows = computeUsage({ css, sources: collectSources(root) });
  if (argv.includes("--check")) {
    const result = checkUsage(rows);
    console.log(printCheck(result));
    return result.failing.length > 0 || result.stale.length > 0 ? 1 : 0;
  }
  const shown = argv.includes("--unused")
    ? rows.filter((r) => r.refs === 0)
    : rows;
  if (argv.includes("--json")) {
    console.log(JSON.stringify(shown, null, 2));
  } else if (argv.includes("--unused")) {
    console.log(shown.map((r) => `.${r.cls}`).join("\n"));
  } else {
    console.log(printTable(shown));
  }
  return 0;
}

if (
  process.argv[1] &&
  import.meta.url === pathToFileURL(process.argv[1]).href
) {
  process.exitCode = main();
}
