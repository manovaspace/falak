// Command-line parsing for the UI gallery. Pure: throws UsageError, prints nothing.
import { GalleryError } from "./errors.mjs";

export const DEFAULT_BASE = "http://fryto.localhost:10102";
export const DEMO_BASE = "https://fryto.falak.demo.manova.space";
export const DEFAULT_WIDTHS = [390, 768, 1440];

export class UsageError extends GalleryError {
  constructor(message) {
    super(message);
    this.name = "UsageError";
  }
}

export const USAGE = `Usage: bun run ui:gallery [options]

Captures every Falak web route at each width and runs mechanical UI checks
(overflow, small targets, unnamed controls, console, HTTP, axe). Writes
.ui-gallery/<YYYYMMDD-HHMMSS>/index.html and metrics.json.

Options:
  --base <url>          origin to test (default ${DEFAULT_BASE})
  --demo                test ${DEMO_BASE}
  --storybook           capture built apps/storybook/storybook-static (no live API)
  --story-prefix <p>    story id prefix in --storybook mode (default pages-)
  --routes <filter>     keep routes whose path contains <filter> or matches it as a regex
  --widths <a,b,c>      viewport widths (default ${DEFAULT_WIDTHS.join(",")})
  --baseline <file>     known failure keys (default scripts/ui-gallery/baseline.json if present)
  --write-baseline      write this run's failure keys to the baseline file, exit 0
  --fresh-login         ignore the saved session; sign in once
  --concurrency <n>     parallel pages (default 4 in --storybook, 1 live; 1-12)
  --settle <ms>         extra wait after fonts+2rAF (default 0 storybook, 150 live)
  --keep <n>            keep only the newest <n> run folders (default 10; 0 = all)
  --no-fail             UI failures do not change the exit code
  --help                print this text

Unit tests (no browser, no network):
  bun run test:scripts        node --test 'scripts/**/*.test.mjs'

Browser: Playwright chrome-headless-shell (bunx playwright-core install chromium-headless-shell)
or UI_GALLERY_CHROME=<path>.

Exit codes: 0 ok, 1 new failures, 2 usage, browser or sign-in error, 3 internal error.
`;

const VALUE_FLAGS = new Set([
  "--base",
  "--routes",
  "--widths",
  "--baseline",
  "--story-prefix",
  "--concurrency",
  "--settle",
  "--keep",
]);
const SWITCHES = new Set([
  "--demo",
  "--storybook",
  "--no-fail",
  "--write-baseline",
  "--fresh-login",
]);

export function parseArgs(argv) {
  if (argv.includes("--help") || argv.includes("-h")) return { help: true };
  const raw = readRawFlags(argv);
  if (raw["--demo"] && raw["--base"]) {
    throw new UsageError("use either --demo or --base, not both");
  }
  if (raw["--storybook"] && (raw["--demo"] || raw["--base"])) {
    throw new UsageError("use --storybook without --demo or --base");
  }
  return {
    help: false,
    storybook: raw["--storybook"] === true,
    storyPrefix: raw["--story-prefix"] ?? "pages-",
    base: normalizeBase(
      raw["--demo"] ? DEMO_BASE : (raw["--base"] ?? DEFAULT_BASE),
    ),
    routes: raw["--routes"] || null,
    widths: parseWidths(raw["--widths"] ?? DEFAULT_WIDTHS.join(",")),
    baseline: raw["--baseline"] ?? null,
    writeBaseline: raw["--write-baseline"] === true,
    freshLogin: raw["--fresh-login"] === true,
    concurrency:
      raw["--concurrency"] === undefined
        ? null
        : parseIntInRange("--concurrency", raw["--concurrency"], 1, 12),
    settleMs:
      raw["--settle"] === undefined
        ? null
        : parseIntInRange("--settle", raw["--settle"], 0, 5000),
    keep:
      raw["--keep"] === undefined
        ? 10
        : parseIntInRange("--keep", raw["--keep"], 0, 1000),
    noFail: raw["--no-fail"] === true,
  };
}

function readRawFlags(argv) {
  const raw = {};
  for (let i = 0; i < argv.length; i += 1) {
    const flag = argv[i];
    if (SWITCHES.has(flag)) {
      raw[flag] = true;
    } else if (VALUE_FLAGS.has(flag)) {
      const value = argv[i + 1];
      if (value === undefined || value.startsWith("--")) {
        throw new UsageError(`${flag} needs a value`);
      }
      raw[flag] = value;
      i += 1;
    } else {
      throw new UsageError(`unknown argument ${flag}`);
    }
  }
  return raw;
}

function normalizeBase(value) {
  let url;
  try {
    url = new URL(value);
  } catch {
    throw new UsageError(`--base is not a URL: ${value}`);
  }
  if (url.protocol !== "http:" && url.protocol !== "https:") {
    throw new UsageError(`--base must be http or https: ${value}`);
  }
  return url.origin;
}

function parseIntInRange(flag, value, min, max) {
  if (!/^\d+$/.test(value)) {
    throw new UsageError(`${flag} must be an integer: ${value}`);
  }
  const parsed = Number(value);
  if (parsed < min || parsed > max) {
    throw new UsageError(`${flag} out of range ${min}-${max}: ${value}`);
  }
  return parsed;
}

function parseWidths(value) {
  const parts = value
    .split(",")
    .map((part) => part.trim())
    .filter(Boolean);
  if (parts.length === 0) throw new UsageError("--widths is empty");
  const widths = parts.map((part) => {
    if (!/^\d+$/.test(part)) throw new UsageError(`bad width: ${part}`);
    const width = Number(part);
    if (width < 200 || width > 3000) {
      throw new UsageError(`width out of range 200-3000: ${part}`);
    }
    return width;
  });
  return [...new Set(widths)];
}
