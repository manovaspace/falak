// Unit tests for the headless shell lookup. Fake executables in a temp dir; no browser.
// Run: node --test scripts/ui-gallery/
import assert from "node:assert/strict";
import { chmod, mkdir, mkdtemp, rm, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { test } from "node:test";
import { findHeadlessShell, SessionError } from "./session.mjs";

const BIN = "chrome-headless-shell";

async function fakeBinary(path, mode = 0o755) {
  await mkdir(join(path, ".."), { recursive: true });
  await writeFile(path, "#!/bin/sh\n");
  await chmod(path, mode);
  return path;
}

async function withTempDir(run) {
  const dir = await mkdtemp(join(tmpdir(), "ui-gallery-session-"));
  try {
    return await run(dir);
  } finally {
    await rm(dir, { recursive: true, force: true });
  }
}

test("linux layout under ~/.cache/ms-playwright is found", async () => {
  await withTempDir(async (home) => {
    const expected = await fakeBinary(
      join(
        home,
        ".cache",
        "ms-playwright",
        "chromium_headless_shell-1200",
        "chrome-headless-shell-linux64",
        BIN,
      ),
    );
    const found = await findHeadlessShell({ home, env: {}, platform: "linux" });
    assert.equal(found, expected);
  });
});

test("newest build is chosen by number, not by name order", async () => {
  await withTempDir(async (home) => {
    const cache = join(home, ".cache", "ms-playwright");
    await fakeBinary(
      join(
        cache,
        "chromium_headless_shell-9",
        "chrome-headless-shell-linux64",
        BIN,
      ),
    );
    const newest = await fakeBinary(
      join(
        cache,
        "chromium_headless_shell-10",
        "chrome-headless-shell-linux64",
        BIN,
      ),
    );
    const found = await findHeadlessShell({ home, env: {}, platform: "linux" });
    assert.equal(found, newest);
  });
});

test("darwin uses ~/Library/Caches/ms-playwright and the mac-arm64 layout", async () => {
  await withTempDir(async (home) => {
    const expected = await fakeBinary(
      join(
        home,
        "Library",
        "Caches",
        "ms-playwright",
        "chromium_headless_shell-1300",
        "chrome-headless-shell-mac-arm64",
        BIN,
      ),
    );
    const found = await findHeadlessShell({
      home,
      env: {},
      platform: "darwin",
    });
    assert.equal(found, expected);
  });
});

test("first executable subdir wins; a non-executable candidate is skipped", async () => {
  await withTempDir(async (home) => {
    const build = join(
      home,
      ".cache",
      "ms-playwright",
      "chromium_headless_shell-1200",
    );
    await fakeBinary(join(build, "chrome-headless-shell-linux64", BIN), 0o644);
    const expected = await fakeBinary(
      join(build, "chrome-headless-shell-mac-x64", BIN),
    );
    const found = await findHeadlessShell({ home, env: {}, platform: "linux" });
    assert.equal(found, expected);
  });
});

test("UI_GALLERY_CHROME override wins over the cache", async () => {
  await withTempDir(async (home) => {
    await fakeBinary(
      join(
        home,
        ".cache",
        "ms-playwright",
        "chromium_headless_shell-1200",
        "chrome-headless-shell-linux64",
        BIN,
      ),
    );
    const custom = await fakeBinary(join(home, "custom", "my-chrome"));
    const found = await findHeadlessShell({
      home,
      env: { UI_GALLERY_CHROME: custom },
      platform: "linux",
    });
    assert.equal(found, custom);
  });
});

test("UI_GALLERY_CHROME pointing at a non-executable file is a SessionError", async () => {
  await withTempDir(async (home) => {
    const notExec = await fakeBinary(join(home, "not-exec"), 0o644);
    await assert.rejects(
      findHeadlessShell({
        home,
        env: { UI_GALLERY_CHROME: notExec },
        platform: "linux",
      }),
      (err) =>
        err instanceof SessionError &&
        err.message.includes("UI_GALLERY_CHROME") &&
        err.message.includes("playwright-core install"),
    );
  });
});

test("PLAYWRIGHT_BROWSERS_PATH is honoured on linux and darwin", async () => {
  await withTempDir(async (root) => {
    const browsers = join(root, "pw-browsers");
    const expected = await fakeBinary(
      join(
        browsers,
        "chromium_headless_shell-1200",
        "chrome-headless-shell-linux64",
        BIN,
      ),
    );
    const env = { PLAYWRIGHT_BROWSERS_PATH: browsers };
    const home = join(root, "empty-home");
    assert.equal(
      await findHeadlessShell({ home, env, platform: "linux" }),
      expected,
    );
    assert.equal(
      await findHeadlessShell({ home, env, platform: "darwin" }),
      expected,
    );
  });
});

test("missing cache throws a SessionError with the install hint", async () => {
  await withTempDir(async (home) => {
    await assert.rejects(
      findHeadlessShell({ home, env: {}, platform: "linux" }),
      (err) =>
        err instanceof SessionError &&
        err.message.includes("playwright-core install") &&
        err.message.endsWith(
          " — install it with: bunx playwright-core install chromium-headless-shell (or set UI_GALLERY_CHROME)",
        ),
    );
  });
});
