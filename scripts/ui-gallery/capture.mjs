// One route at one width: navigate, settle, collect checks, screenshot.
import { join } from "node:path";
import { collectDomChecks, runAxeInPage } from "./checks.mjs";
import { slugOf } from "./routes.mjs";

const NAV_TIMEOUT_MS = 30_000;
const FONTS_TIMEOUT_MS = 3_000;
const DEFAULT_LIVE_SETTLE_MS = 150;
const DEFAULT_STORYBOOK_SETTLE_MS = 0;
const JPEG_QUALITY = 55;
const TARGET_WIDTHS = [390, 768];
const AXE_WIDTHS = [390, 1440];
const HTTP_RESOURCE_TYPES = new Set(["document", "fetch", "xhr"]);
const MAX_CONSOLE_TEXT = 500;

// Responses that are expected when nobody is signed in. Ignored only on public
// captures (routes visited before sign-in); everywhere else they are failures.
export const EXPECTED_SIGNED_OUT = [
  { path: "/api/v1/auth/refresh", status: 401 },
];
const RESOURCE_STATUS_TEXT =
  /^Failed to load resource: the server responded with a status of (\d{3})\b/;

export function isExpectedSignedOut(path, status) {
  return EXPECTED_SIGNED_OUT.some(
    (entry) => entry.path === path && entry.status === status,
  );
}

// Chromium console line for a failed resource; `locationUrl` is msg.location().url.
// Empty location (not reported by Chromium) matches on status alone.
export function isExpectedSignedOutConsole(text, locationUrl) {
  const match = RESOURCE_STATUS_TEXT.exec(String(text));
  if (!match) return false;
  const status = Number(match[1]);
  if (!locationUrl)
    return EXPECTED_SIGNED_OUT.some((entry) => entry.status === status);
  try {
    return isExpectedSignedOut(new URL(locationUrl).pathname, status);
  } catch {
    return false;
  }
}

export function viewportHeight(width) {
  if (width === 390) return 844;
  if (width === 768) return 1024;
  return 900;
}

// Returns the capture record used in metrics.json for one route at one width.
export async function captureRoute({
  page,
  base,
  route,
  width,
  shotsDir,
  warnings,
  axeSource,
  isPublic = false,
  storybook = false,
  settleMs = null,
}) {
  const [capture] = await captureWidths({
    page,
    base,
    route,
    widths: [width],
    shotsDir,
    warnings,
    axeSource,
    isPublic,
    storybook,
    settleMs,
  });
  return capture;
}

// Loads a route once, then resizes across every requested width.
export async function captureWidths({
  page,
  base,
  route,
  widths,
  shotsDir,
  warnings,
  axeSource,
  isPublic = false,
  storybook = false,
  settleMs = null,
}) {
  const url = new URL(route, base).href;
  const firstLabel = `${route} ${widths[0]}px`;
  const tap = createTap(new URL(base).origin, isPublic);
  const waitMs =
    settleMs ??
    (storybook ? DEFAULT_STORYBOOK_SETTLE_MS : DEFAULT_LIVE_SETTLE_MS);
  const captures = [];
  attachTap(page, tap);
  try {
    await page.setViewportSize({
      width: widths[0],
      height: viewportHeight(widths[0]),
    });
    await navigate(page, url, firstLabel, warnings, storybook);
    if (storybook) {
      await waitForStoryRoot(page);
    }
    await waitForSettled(page, waitMs);
    const finalUrl = page.url();
    const redirect = storybook ? null : redirectOf(route, finalUrl);
    if (redirect) warnings.push(`${firstLabel}: redirected to ${redirect.to}`);

    for (let i = 0; i < widths.length; i += 1) {
      const width = widths[i];
      const label = `${route} ${width}px`;
      if (i > 0) {
        await page.setViewportSize({ width, height: viewportHeight(width) });
        await waitForFrames(page);
      }
      const dom = await readDomChecks(
        page,
        TARGET_WIDTHS.includes(width),
        label,
        warnings,
      );
      const shot = await takeShot(
        page,
        shotsDir,
        route,
        width,
        label,
        warnings,
      );
      const axe = AXE_WIDTHS.includes(width)
        ? await runAxe(page, axeSource, label, warnings)
        : null;
      captures.push({
        width,
        shot,
        finalUrl,
        overflow: dom.overflow,
        smallTargets: dom.smallTargets,
        unnamed: dom.unnamed,
        console: tap.console.splice(0),
        http: tap.http.splice(0),
        axe,
        redirect: i === 0 ? redirect : null,
      });
    }
    return captures;
  } finally {
    detachTap(page, tap);
  }
}

async function waitForStoryRoot(page) {
  await page
    .waitForFunction(
      () =>
        (document.querySelector("#storybook-root")?.childElementCount ?? 0) > 0,
      undefined,
      { timeout: 10_000 },
    )
    .catch(() => undefined);
}

async function waitForFrames(page) {
  await page
    .evaluate(
      () =>
        new Promise((resolve) =>
          requestAnimationFrame(() => requestAnimationFrame(() => resolve())),
        ),
    )
    .catch(() => undefined);
}

async function waitForSettled(page, settleMs) {
  await page
    .evaluate(
      (timeoutMs) =>
        Promise.race([
          document.fonts?.ready?.catch(() => undefined) ?? Promise.resolve(),
          new Promise((resolve) => setTimeout(resolve, timeoutMs)),
        ]).then(
          () =>
            new Promise((resolve) =>
              requestAnimationFrame(() =>
                requestAnimationFrame(() => resolve()),
              ),
            ),
        ),
      FONTS_TIMEOUT_MS,
    )
    .catch(() => undefined);
  if (settleMs > 0) await page.waitForTimeout(settleMs);
}

function createTap(origin, isPublic) {
  const tap = { origin, console: [], http: [] };
  tap.onConsole = (msg) => {
    if (msg.type() !== "error") return;
    if (isPublic && isExpectedSignedOutConsole(msg.text(), msg.location()?.url))
      return;
    tap.console.push(clip(msg.text()));
  };
  tap.onPageError = (err) =>
    tap.console.push(clip(err?.message ?? String(err)));
  tap.onResponse = (response) => {
    if (!HTTP_RESOURCE_TYPES.has(response.request().resourceType())) return;
    const responseUrl = new URL(response.url());
    if (responseUrl.origin !== tap.origin || response.status() < 400) return;
    if (
      isPublic &&
      isExpectedSignedOut(responseUrl.pathname, response.status())
    )
      return;
    tap.http.push({ status: response.status(), path: responseUrl.pathname });
  };
  return tap;
}

function attachTap(page, tap) {
  page.on("console", tap.onConsole);
  page.on("pageerror", tap.onPageError);
  page.on("response", tap.onResponse);
}

function detachTap(page, tap) {
  page.off("console", tap.onConsole);
  page.off("pageerror", tap.onPageError);
  page.off("response", tap.onResponse);
}

function clip(text) {
  return String(text).slice(0, MAX_CONSOLE_TEXT);
}

async function navigate(page, url, label, warnings, storybook = false) {
  try {
    await page.goto(url, {
      waitUntil: storybook ? "domcontentloaded" : "networkidle",
      timeout: NAV_TIMEOUT_MS,
    });
  } catch (err) {
    const reason =
      err.name === "TimeoutError"
        ? "not idle after 30 s, captured what loaded"
        : firstLine(err);
    warnings.push(`${label}: navigation ${reason}`);
  }
}

async function readDomChecks(page, withTargets, label, warnings) {
  try {
    return await page.evaluate(collectDomChecks, withTargets);
  } catch (err) {
    warnings.push(`${label}: DOM checks not run: ${firstLine(err)}`);
    return {
      overflow: { document: false, elements: [] },
      smallTargets: withTargets ? [] : null,
      unnamed: [],
    };
  }
}

async function takeShot(page, shotsDir, route, width, label, warnings) {
  const name = `${slugOf(route)}__${width}.jpg`;
  try {
    await page.screenshot({
      path: join(shotsDir, name),
      type: "jpeg",
      quality: JPEG_QUALITY,
      animations: "disabled",
    });
    return `shots/${name}`;
  } catch (err) {
    warnings.push(`${label}: screenshot failed: ${firstLine(err)}`);
    return null;
  }
}

async function runAxe(page, axeSource, label, warnings) {
  try {
    const hasAxe = await page.evaluate(() => Boolean(window.axe));
    if (!hasAxe) await page.addScriptTag({ path: axeSource });
    for (let attempt = 0; attempt < 5; attempt += 1) {
      try {
        return await page.evaluate(runAxeInPage);
      } catch (err) {
        if (
          attempt < 4 &&
          String(err?.message ?? err).includes("Axe is already running")
        ) {
          await page.waitForTimeout(200);
          continue;
        }
        throw err;
      }
    }
    return null;
  } catch (err) {
    warnings.push(`${label}: axe not run: ${firstLine(err)}`);
    return null;
  }
}

// Compares the requested path with the path the browser ended on (trailing slash ignored).
function redirectOf(route, finalUrl) {
  const requested = trimSlash(
    new URL(route, "http://placeholder.invalid").pathname,
  );
  let landed;
  try {
    landed = trimSlash(new URL(finalUrl).pathname);
  } catch {
    return null;
  }
  return landed === requested ? null : { to: landed };
}

function trimSlash(path) {
  return path.length > 1 ? path.replace(/\/+$/, "") : path;
}

function firstLine(err) {
  return String(err?.message ?? err).split("\n")[0];
}
