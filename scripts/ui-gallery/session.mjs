// Browser launch, saved-session reuse and the single quick sign-in per run.

import { constants } from "node:fs";
import {
  access,
  chmod,
  mkdir,
  readdir,
  readFile,
  stat,
} from "node:fs/promises";
import { homedir } from "node:os";
import { dirname, join } from "node:path";
import { chromium } from "playwright-core";
import { GalleryError } from "./errors.mjs";

const NAV_TIMEOUT_MS = 30_000;
const SETTLE_AFTER_LOGIN_MS = 3_500;
const LOGIN_PATH = "/login";
const SESSION_MAX_AGE_MS = 6 * 60 * 60 * 1000;

export class SessionError extends GalleryError {
  constructor(message) {
    super(message);
    this.name = "SessionError";
  }
}

export function sessionFile(root, base) {
  return join(root, ".ui-gallery", `auth-${new URL(base).hostname}.json`);
}

export function isLoginUrl(url) {
  try {
    return new URL(String(url)).pathname.startsWith(LOGIN_PATH);
  } catch {
    return false;
  }
}

const INSTALL_HINT =
  " — install it with: bunx playwright-core install chromium-headless-shell (or set UI_GALLERY_CHROME)";
const HEADLESS_SHELL_BINARY = "chrome-headless-shell";
// Tried in order inside the newest chromium_headless_shell-<n> directory.
const HEADLESS_SHELL_SUBDIRS = [
  "chrome-headless-shell-linux64",
  "chrome-headless-shell-mac-arm64",
  "chrome-headless-shell-mac-x64",
];

// PLAYWRIGHT_BROWSERS_PATH, else the per-OS Playwright cache under home.
export function browserCacheDir({ home, env, platform }) {
  if (env.PLAYWRIGHT_BROWSERS_PATH) return env.PLAYWRIGHT_BROWSERS_PATH;
  if (platform === "darwin") {
    return join(home, "Library", "Caches", "ms-playwright");
  }
  return join(home, ".cache", "ms-playwright");
}

async function isExecutableFile(path) {
  try {
    const info = await stat(path);
    if (!info.isFile()) return false;
    await access(path, constants.X_OK);
    return true;
  } catch {
    return false;
  }
}

// UI_GALLERY_CHROME wins. Otherwise the newest chromium_headless_shell-<n> directory,
// by number. Strict: no fallback to older builds.
export async function findHeadlessShell({
  home = homedir(),
  env = process.env,
  platform = process.platform,
} = {}) {
  const override = env.UI_GALLERY_CHROME;
  if (override) {
    if (!(await isExecutableFile(override))) {
      throw new SessionError(
        `UI_GALLERY_CHROME is not an executable file: ${override}${INSTALL_HINT}`,
      );
    }
    return override;
  }
  const cacheDir = browserCacheDir({ home, env, platform });
  let names;
  try {
    names = await readdir(cacheDir);
  } catch {
    throw new SessionError(
      `no Playwright browser cache at ${cacheDir}${INSTALL_HINT}`,
    );
  }
  const newest = names
    .map((name) => ({
      name,
      match: /^chromium_headless_shell-(\d+)$/.exec(name),
    }))
    .filter((entry) => entry.match)
    .sort((a, b) => Number(b.match[1]) - Number(a.match[1]))[0];
  if (!newest) {
    throw new SessionError(
      `no chromium_headless_shell-* directory under ${cacheDir}${INSTALL_HINT}`,
    );
  }
  const buildDir = join(cacheDir, newest.name);
  for (const subdir of HEADLESS_SHELL_SUBDIRS) {
    const candidate = join(buildDir, subdir, HEADLESS_SHELL_BINARY);
    if (await isExecutableFile(candidate)) return candidate;
  }
  throw new SessionError(
    `no executable ${HEADLESS_SHELL_BINARY} under ${buildDir} (tried ${HEADLESS_SHELL_SUBDIRS.join(", ")})${INSTALL_HINT}`,
  );
}

export async function launchBrowser() {
  const executablePath = await findHeadlessShell();
  try {
    return await chromium.launch({ executablePath, headless: true });
  } catch (err) {
    throw new SessionError(`browser failed to launch: ${firstLine(err)}`);
  }
}

// Saved cookies if the file exists, is younger than 6 h and has cookies; otherwise null.
async function readSavedSession(file, now = Date.now()) {
  let info;
  try {
    info = await stat(file);
  } catch {
    return null;
  }
  const ageMs = now - info.mtimeMs;
  if (ageMs > SESSION_MAX_AGE_MS) return null;
  let cookies;
  try {
    cookies = JSON.parse(await readFile(file, "utf8")).cookies;
  } catch {
    return null;
  }
  if (!Array.isArray(cookies) || cookies.length === 0) return null;
  return { cookies, ageMinutes: Math.round(ageMs / 60000) };
}

// Reuses the saved session when the probe lands on the app; otherwise signs in once.
// Only cookies are restored: the web app keeps the access token in memory and
// restores it from the refresh cookie.
export async function establishSession({
  context,
  page,
  base,
  file,
  freshLogin,
}) {
  let rejected = false;
  if (!freshLogin) {
    const saved = await readSavedSession(file);
    if (saved) {
      await context.addCookies(saved.cookies);
      if (await probeSignedIn(page, base)) {
        return { mode: "reused", file, ageMinutes: saved.ageMinutes };
      }
      await context.clearCookies();
      rejected = true;
    }
  }
  await signInOnce(page, base);
  await saveSession(context, file);
  let reason = null;
  if (freshLogin) reason = "--fresh-login";
  else if (rejected) reason = "saved session rejected by probe";
  return { mode: "signed in", file, reason };
}

// Writes the browser's current cookies. The refresh cookie rotates on every page
// load, so call this after the captures, not only after sign-in.
export async function saveSession(context, file) {
  await mkdir(dirname(file), { recursive: true });
  await context.storageState({ path: file });
  await chmod(file, 0o600);
}

async function probeSignedIn(page, base) {
  try {
    await page.goto(`${base}/`, {
      waitUntil: "networkidle",
      timeout: NAV_TIMEOUT_MS,
    });
  } catch {
    // Keep whatever loaded; the URL decides below.
  }
  const url = page.url();
  return url.startsWith(base) && !isLoginUrl(url);
}

// One click on the first quick sign-in account. Never retried: sign-in is rate limited.
async function signInOnce(page, base) {
  const loginUrl = `${base}${LOGIN_PATH}`;
  try {
    await page.goto(loginUrl, {
      waitUntil: "domcontentloaded",
      timeout: NAV_TIMEOUT_MS,
    });
  } catch (err) {
    throw new SessionError(`cannot open ${loginUrl}: ${firstLine(err)}`);
  }
  const heading = page.locator("#demo-login-heading");
  try {
    await heading.waitFor({ state: "visible", timeout: NAV_TIMEOUT_MS });
  } catch {
    throw new SessionError(
      `no quick sign-in block (#demo-login-heading) on ${loginUrl}`,
    );
  }
  const firstAccount = heading
    .locator("xpath=ancestor::*[.//button][1]")
    .locator("button")
    .first();
  try {
    await firstAccount.click({ timeout: NAV_TIMEOUT_MS });
  } catch (err) {
    throw new SessionError(
      `could not click the first quick sign-in button: ${firstLine(err)}`,
    );
  }
  try {
    await page.waitForURL((url) => !isLoginUrl(url), {
      timeout: NAV_TIMEOUT_MS,
    });
  } catch {
    const alert = await alertText(page);
    throw new SessionError(
      `still on ${LOGIN_PATH} after one quick sign-in (${alert}); not retrying, sign-in is rate limited`,
    );
  }
  await page.waitForTimeout(SETTLE_AFTER_LOGIN_MS);
}

async function alertText(page) {
  const text = await page
    .locator('[role="alert"]')
    .first()
    .textContent({ timeout: 1000 })
    .catch(() => null);
  const clean = (text ?? "").replace(/\s+/g, " ").trim().slice(0, 160);
  return clean ? `page says: ${clean}` : "no alert on page";
}

function firstLine(err) {
  return String(err?.message ?? err).split("\n")[0];
}
