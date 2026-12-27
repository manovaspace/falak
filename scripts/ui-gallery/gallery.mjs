/*
 * UI gallery: screenshot contact sheet plus mechanical checks for the Falak web app.
 *
 * Usage:
 *   bun run ui:gallery                          local, http://fryto.localhost:10102
 *   bun run ui:gallery -- --demo                https://fryto.falak.demo.manova.space
 *   bun run ui:gallery -- --routes '^/(inventory|finance)' --widths 390,1440
 *   bun run ui:gallery -- --no-fail             report only; UI failures keep exit 0
 *   bun run ui:gallery -- --write-baseline      accept the current failures as known
 *   bun run ui:gallery -- --fresh-login         ignore the saved session
 *   bun run ui:gallery -- --help
 *   bun run test:scripts                      unit tests for the gallery (no browser)
 *
 * Routes: every page.tsx under apps/web/src/app, minus route groups. Dynamic
 * segments come from routes.config.mjs. Sign-in is rate limited: at most one
 * quick sign-in per run; the session is saved to .ui-gallery/auth-<host>.json
 * and reused for 6 h when a probe still lands on the app.
 *
 * Output: .ui-gallery/<YYYYMMDD-HHMMSS>/index.html and metrics.json;
 * .ui-gallery/latest points at the newest run.
 * Exit: 0 ok, 1 new failures against the baseline, 2 usage, browser or sign-in
 * error, 3 internal error.
 */
import { mkdir, readdir, rm } from "node:fs/promises";
import { dirname, join, relative, resolve } from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";
import { parseArgs, USAGE, UsageError } from "./args.mjs";
import { captureWidths } from "./capture.mjs";
import { GalleryError } from "./errors.mjs";
import {
  CHECK_NAMES,
  failuresOf,
  newFailureKeys,
  readBaseline,
  sortedUnique,
  writeBaseline,
} from "./failures.mjs";
import {
  runStamp,
  sessionText,
  updateLatest,
  writeRunFiles,
} from "./report.mjs";
import {
  discoverRouteTemplates,
  makeFilter,
  planRoutes,
  resolveLinkRoute,
} from "./routes.mjs";
import {
  establishSession,
  launchBrowser,
  saveSession,
  sessionFile,
} from "./session.mjs";
import { readStorybookStories, serveStorybookStatic } from "./storybook.mjs";

const SCRIPT_DIR = dirname(fileURLToPath(import.meta.url));
const ROOT = resolve(SCRIPT_DIR, "..", "..");
const APP_DIR = join(ROOT, "apps", "web", "src", "app");
const STORYBOOK_STATIC_DIR = join(
  ROOT,
  "apps",
  "storybook",
  "storybook-static",
);
const OUT_ROOT = join(ROOT, ".ui-gallery");
const DEFAULT_BASELINE = join(SCRIPT_DIR, "baseline.json");
const STORYBOOK_BASELINE = join(SCRIPT_DIR, "baseline.storybook.json");
const AXE_SOURCE = join(ROOT, "node_modules", "axe-core", "axe.min.js");
const EXIT = { ok: 0, newFailures: 1, usage: 2, internal: 3 };
const PRINT_KEYS = 10;
const PRINT_WARNINGS = 15;

async function main(argv) {
  let opts;
  try {
    opts = parseArgs(argv);
  } catch (err) {
    if (!(err instanceof UsageError)) throw err;
    process.stderr.write(`ui-gallery: ${err.message}\n\n${USAGE}`);
    return EXIT.usage;
  }
  if (opts.help) {
    process.stdout.write(USAGE);
    return EXIT.ok;
  }
  try {
    return await run(opts);
  } catch (err) {
    if (!(err instanceof GalleryError)) throw err;
    process.stderr.write(`ui-gallery: ${err.message}\n`);
    return EXIT.usage;
  }
}

async function run(opts) {
  if (opts.storybook) return runStorybook(opts);
  const startedAt = new Date();
  const stamp = runStamp(startedAt);
  const runDir = join(OUT_ROOT, stamp);
  const shotsDir = join(runDir, "shots");
  const baselinePath = opts.baseline
    ? resolve(process.cwd(), opts.baseline)
    : DEFAULT_BASELINE;
  const known = await readBaseline(baselinePath);
  if (known === null && opts.baseline && !opts.writeBaseline) {
    throw new GalleryError(`baseline file not found: ${baselinePath}`);
  }

  const config = (await import("./routes.config.mjs")).default;
  const templates = await discoverRouteTemplates(APP_DIR);
  const plan = planRoutes({
    templates,
    config,
    matches: makeFilter(opts.routes),
  });
  await mkdir(shotsDir, { recursive: true });

  const ctx = {
    base: opts.base,
    widths: opts.widths,
    shotsDir,
    settleMs: opts.settleMs,
    warnings: [...plan.warnings],
    routes: [],
  };
  const needsSession = plan.items.some((item) => item.mode !== "public");
  let session = { mode: "not needed" };

  const browser = await launchBrowser();
  let context = null;
  try {
    context = await browser.newContext({
      deviceScaleFactor: 1,
      locale: "fa-IR",
    });
    const page = await context.newPage();
    for (const item of plan.items) {
      if (item.mode === "public") {
        await captureEntry(ctx, page, item.template, true, item.template);
      }
    }
    if (needsSession) {
      session = await establishSession({
        context,
        page,
        base: opts.base,
        file: sessionFile(ROOT, opts.base),
        freshLogin: opts.freshLogin,
      });
    }
    for (const item of plan.items) {
      if (item.mode === "public") continue;
      for (const route of await expandItem(ctx, page, item)) {
        await captureEntry(ctx, page, route, false, item.template);
      }
    }
  } finally {
    // Save last: the refresh cookie rotated during the captures.
    if (context && session.file) {
      await saveSession(context, session.file).catch(() => undefined);
    }
    await browser.close();
  }

  const failures = ctx.routes.flatMap((entry) =>
    entry.captures.flatMap((capture) => failuresOf(entry.template, capture)),
  );
  const keys = sortedUnique(failures.map((f) => f.key));
  if (opts.writeBaseline) await writeBaseline(baselinePath, keys);
  const newFailures = opts.writeBaseline
    ? []
    : newFailureKeys(keys, known ?? new Set());

  const metrics = {
    base: opts.base,
    startedAt: startedAt.toISOString(),
    widths: opts.widths,
    session: describeSession(session),
    routes: ctx.routes,
    skipped: plan.skipped,
    warnings: ctx.warnings,
    newFailures,
    totals: {
      byCheck: countByCheck(failures),
      newFailures: newFailures.length,
    },
  };
  await writeRunFiles(runDir, metrics);
  await updateLatest(OUT_ROOT, stamp);
  await pruneOldRuns(OUT_ROOT, opts.keep);
  printSummary({ runDir, metrics, keys, baselinePath, opts, startedAt });
  return opts.noFail || opts.writeBaseline || newFailures.length === 0
    ? EXIT.ok
    : EXIT.newFailures;
}

// Concrete routes for a plan item, resolving `pending` dynamic items by visiting `from`.
async function expandItem(ctx, page, item) {
  if (item.mode === "auth") return item.routes;
  const route = await resolveLinkRoute(page, ctx.base, item);
  if (route === null) {
    ctx.warnings.push(
      `${item.template}: no link on ${item.from} matches ${item.link}; skipped`,
    );
    return [];
  }
  return [route];
}

async function captureEntry(
  ctx,
  page,
  route,
  isPublic,
  template,
  storybook = false,
) {
  const captures = await captureWidths({
    page,
    base: ctx.base,
    route,
    widths: ctx.widths,
    shotsDir: ctx.shotsDir,
    warnings: ctx.warnings,
    axeSource: AXE_SOURCE,
    isPublic,
    storybook,
    settleMs: ctx.settleMs,
  });
  ctx.routes.push({
    template,
    route,
    url: new URL(route, ctx.base).href,
    captures,
  });
}

async function runStorybook(opts) {
  const startedAt = new Date();
  const stamp = runStamp(startedAt);
  const runDir = join(OUT_ROOT, stamp);
  const shotsDir = join(runDir, "shots");
  const baselinePath = opts.baseline
    ? resolve(process.cwd(), opts.baseline)
    : STORYBOOK_BASELINE;
  const known = await readBaseline(baselinePath);
  if (known === null && opts.baseline && !opts.writeBaseline) {
    throw new GalleryError(`baseline file not found: ${baselinePath}`);
  }

  const stories = await readStorybookStories(STORYBOOK_STATIC_DIR, {
    prefix: opts.storyPrefix,
    filter: opts.routes,
  });
  if (stories.length === 0) {
    throw new GalleryError(
      `no stories match prefix "${opts.storyPrefix}"${opts.routes ? ` and filter "${opts.routes}"` : ""}`,
    );
  }
  await mkdir(shotsDir, { recursive: true });

  const server = await serveStorybookStatic(STORYBOOK_STATIC_DIR);
  const concurrency = Math.min(opts.concurrency ?? 4, stories.length);
  const results = new Array(stories.length);
  const workerWarnings = Array.from({ length: stories.length }, () => []);
  const session = { mode: "not needed" };
  const browser = await launchBrowser();
  try {
    const context = await browser.newContext({
      deviceScaleFactor: 1,
      locale: "fa-IR",
    });
    let nextIndex = 0;
    const workers = Array.from({ length: concurrency }, async () => {
      const page = await context.newPage();
      try {
        while (true) {
          const index = nextIndex;
          nextIndex += 1;
          if (index >= stories.length) break;
          const story = stories[index];
          const captures = await captureWidths({
            page,
            base: server.origin,
            route: story.route,
            widths: opts.widths,
            shotsDir,
            warnings: workerWarnings[index],
            axeSource: AXE_SOURCE,
            isPublic: false,
            storybook: true,
            settleMs: opts.settleMs,
          });
          results[index] = {
            template: story.template,
            route: story.route,
            url: new URL(story.route, server.origin).href,
            captures,
          };
        }
      } finally {
        await page.close().catch(() => undefined);
      }
    });
    await Promise.all(workers);
  } finally {
    await browser.close();
    await server.close();
  }
  const ctx = {
    base: server.origin,
    widths: opts.widths,
    shotsDir,
    warnings: workerWarnings.flat(),
    routes: results,
  };

  const failures = ctx.routes.flatMap((entry) =>
    entry.captures.flatMap((capture) => failuresOf(entry.template, capture)),
  );
  const keys = sortedUnique(failures.map((f) => f.key));
  if (opts.writeBaseline) await writeBaseline(baselinePath, keys);
  const newFailures = opts.writeBaseline
    ? []
    : newFailureKeys(keys, known ?? new Set());

  const metrics = {
    base: `storybook:${STORYBOOK_STATIC_DIR}`,
    startedAt: startedAt.toISOString(),
    widths: opts.widths,
    session: describeSession(session),
    routes: ctx.routes,
    skipped: [],
    warnings: ctx.warnings,
    newFailures,
    totals: {
      byCheck: countByCheck(failures),
      newFailures: newFailures.length,
    },
  };
  await writeRunFiles(runDir, metrics);
  await updateLatest(OUT_ROOT, stamp);
  await pruneOldRuns(OUT_ROOT, opts.keep);
  printSummary({ runDir, metrics, keys, baselinePath, opts, startedAt });
  return opts.noFail || opts.writeBaseline || newFailures.length === 0
    ? EXIT.ok
    : EXIT.newFailures;
}

const RUN_STAMP_RE = /^\d{8}-\d{6}$/;

async function pruneOldRuns(outRoot, keep) {
  if (!keep || keep <= 0) return;
  let entries;
  try {
    entries = await readdir(outRoot, { withFileTypes: true });
  } catch {
    return;
  }
  const stamps = entries
    .filter((entry) => entry.isDirectory() && RUN_STAMP_RE.test(entry.name))
    .map((entry) => entry.name)
    .sort()
    .reverse();
  const stale = stamps.slice(keep);
  await Promise.all(
    stale.map((name) =>
      rm(join(outRoot, name), { recursive: true, force: true }).catch(
        () => undefined,
      ),
    ),
  );
}

function describeSession(session) {
  if (session.mode === "not needed") return { mode: session.mode };
  return {
    mode: session.mode,
    file: relative(ROOT, session.file),
    ageMinutes: session.ageMinutes ?? null,
    reason: session.reason ?? null,
  };
}

function countByCheck(failures) {
  const counts = Object.fromEntries(CHECK_NAMES.map((name) => [name, 0]));
  for (const failure of failures) counts[failure.check] += 1;
  return counts;
}

function printSummary({
  runDir,
  metrics,
  keys,
  baselinePath,
  opts,
  startedAt,
}) {
  const elapsedSec = ((Date.now() - startedAt.getTime()) / 1000).toFixed(1);
  const lines = [
    `ui-gallery: ${runDir}`,
    `open: ${pathToFileURL(join(runDir, "index.html")).href}`,
    `session: ${sessionText(metrics.session)}`,
    `routes: ${metrics.routes.length} captured, ${metrics.skipped.length} skipped; widths ${opts.widths.join(",")}; ${elapsedSec}s`,
    `checks: ${CHECK_NAMES.map((name) => `${name} ${metrics.totals.byCheck[name]}`).join(", ")}`,
  ];
  if (opts.writeBaseline) {
    lines.push(
      `baseline written: ${relative(ROOT, baselinePath)} (${keys.length} keys)`,
    );
  } else {
    lines.push(`new failures: ${metrics.totals.newFailures}`);
  }
  for (const key of metrics.newFailures.slice(0, PRINT_KEYS)) {
    lines.push(`  NEW ${key}`);
  }
  if (metrics.newFailures.length > PRINT_KEYS) {
    lines.push(
      `  ... ${metrics.newFailures.length - PRINT_KEYS} more in metrics.json`,
    );
  }
  for (const warning of metrics.warnings.slice(0, PRINT_WARNINGS)) {
    lines.push(`warning: ${warning}`);
  }
  if (metrics.warnings.length > PRINT_WARNINGS) {
    lines.push(
      `... ${metrics.warnings.length - PRINT_WARNINGS} more warnings in metrics.json`,
    );
  }
  process.stdout.write(`${lines.join("\n")}\n`);
}

main(process.argv.slice(2)).then(
  (code) => {
    process.exitCode = code;
  },
  (err) => {
    process.stderr.write(`ui-gallery: internal error: ${err?.stack ?? err}\n`);
    process.exitCode = EXIT.internal;
  },
);
