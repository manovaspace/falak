// Failure keys, the baseline file, and per-capture failure lists.
// Keys must stay stable across runs: they are what the baseline stores.
import { mkdir, readFile, writeFile } from "node:fs/promises";
import { dirname } from "node:path";

export const CHECK_NAMES = [
  "overflow",
  "smallTargets",
  "unnamed",
  "console",
  "http",
  "axe",
];

const OVERFLOW_GATE_WIDTH = 390;
const CONSOLE_KEY_LENGTH = 120;

export function failureKey(route, width, check, detail) {
  return `${route}|${width}|${check}|${detail}`;
}

const UUID_PATTERN =
  /[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}/gi;
const LONG_HEX_PATTERN = /[0-9a-f]{8,}/gi;

// Per-record ids (UUIDs, 8+ hex or digit runs) become "#" so keys stay stable.
export function stableDetail(text) {
  return String(text).replace(UUID_PATTERN, "#").replace(LONG_HEX_PATTERN, "#");
}

// Digits become "#" so counts and ids do not change the key; whitespace collapses.
export function consoleDetail(text) {
  return String(text)
    .replace(/\s+/g, " ")
    .replace(/\d/g, "#")
    .slice(0, CONSOLE_KEY_LENGTH);
}

export function httpDetail(status, path) {
  return `${status} ${path}`;
}

export function axeDetail(violation) {
  const first = violation.targets?.[0];
  return first ? `${violation.id} ${first}` : violation.id;
}

// Failures of one capture, keyed by route template. Identical keys collapse into
// one failure with a count. Overflow only fails at 390 px.
export function failuresOf(template, capture) {
  const out = [];
  const byKey = new Map();
  const add = (check, rawDetail) => {
    const detail = stableDetail(rawDetail);
    const key = failureKey(template, capture.width, check, detail);
    const existing = byKey.get(key);
    if (existing) {
      existing.count += 1;
      return;
    }
    const failure = { key, check, width: capture.width, detail, count: 1 };
    byKey.set(key, failure);
    out.push(failure);
  };
  if (capture.width === OVERFLOW_GATE_WIDTH) {
    if (capture.overflow.document) add("overflow", "document");
    for (const el of capture.overflow.elements) add("overflow", el);
  }
  for (const target of capture.smallTargets ?? [])
    add("smallTargets", target.el);
  for (const el of capture.unnamed ?? []) add("unnamed", el);
  for (const message of capture.console) add("console", consoleDetail(message));
  for (const response of capture.http) {
    add("http", httpDetail(response.status, response.path));
  }
  for (const violation of capture.axe ?? []) add("axe", axeDetail(violation));
  return out;
}

export function sortedUnique(keys) {
  return [...new Set(keys)].sort();
}

export function newFailureKeys(keys, known) {
  return sortedUnique(keys.filter((key) => !known.has(key)));
}

export function serializeBaseline(keys) {
  return `${JSON.stringify({ keys: sortedUnique(keys) }, null, 2)}\n`;
}

// Accepts {"keys": [...]} (written by this script) or a bare array.
export function parseBaseline(text) {
  const data = JSON.parse(text);
  const list = Array.isArray(data) ? data : data?.keys;
  if (!Array.isArray(list) || !list.every((key) => typeof key === "string")) {
    throw new Error(
      "baseline must be an array of keys or an object with a keys array",
    );
  }
  return new Set(list);
}

// Returns null when the file does not exist.
export async function readBaseline(file) {
  let text;
  try {
    text = await readFile(file, "utf8");
  } catch (err) {
    if (err.code === "ENOENT") return null;
    throw err;
  }
  return parseBaseline(text);
}

export async function writeBaseline(file, keys) {
  await mkdir(dirname(file), { recursive: true });
  await writeFile(file, serializeBaseline(keys));
}
