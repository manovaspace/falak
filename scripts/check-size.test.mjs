import assert from "node:assert/strict";
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
import { describe, it } from "node:test";
import { lineCount, runSize } from "./check-size.mjs";

function tree(files) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), "check-size-"));
  for (const [rel, text] of Object.entries(files)) {
    const abs = path.join(dir, rel);
    fs.mkdirSync(path.dirname(abs), { recursive: true });
    fs.writeFileSync(abs, text);
  }
  return dir;
}

const lines = (n) =>
  `${Array.from({ length: n }, (_, i) => `line ${i}`).join("\n")}\n`;

describe("lineCount", () => {
  it("counts like wc -l for newline-terminated files", () => {
    assert.equal(lineCount(lines(3)), 3);
    assert.equal(lineCount(""), 0);
  });

  it("counts a final line without a newline", () => {
    assert.equal(lineCount("a\nb"), 2);
  });
});

describe("runSize", () => {
  it("passes a file within the budget", () => {
    const srcDir = tree({ "components/Small.tsx": lines(10) });
    const r = runSize({ srcDir, max: 400, allow: {}, exempt: new Set() });
    assert.deepEqual(r.failing, []);
    assert.deepEqual(r.stale, []);
  });

  it("fails a file over the budget with no allowance", () => {
    const srcDir = tree({ "components/Big.tsx": lines(12) });
    const r = runSize({ srcDir, max: 10, allow: {}, exempt: new Set() });
    assert.deepEqual(r.failing, [
      { file: "components/Big.tsx", found: 12, allowed: 10 },
    ]);
  });

  it("passes an allowed file at its exact count", () => {
    const srcDir = tree({ "lib/data/big.ts": lines(12) });
    const r = runSize({
      srcDir,
      max: 10,
      allow: { "lib/data/big.ts": 12 },
      exempt: new Set(),
    });
    assert.deepEqual(r.failing, []);
    assert.deepEqual(r.stale, []);
  });

  it("fails an allowed file that grows", () => {
    const srcDir = tree({ "lib/data/big.ts": lines(13) });
    const r = runSize({
      srcDir,
      max: 10,
      allow: { "lib/data/big.ts": 12 },
      exempt: new Set(),
    });
    assert.deepEqual(r.failing, [
      { file: "lib/data/big.ts", found: 13, allowed: 12 },
    ]);
  });

  it("marks an allowed file that shrank as stale until its entry is lowered", () => {
    const srcDir = tree({ "lib/data/big.ts": lines(11) });
    const r = runSize({
      srcDir,
      max: 10,
      allow: { "lib/data/big.ts": 12 },
      exempt: new Set(),
    });
    assert.deepEqual(r.failing, []);
    assert.equal(r.stale.length, 1);
    assert.equal(r.stale[0].file, "lib/data/big.ts");
  });

  it("marks an allowed file now within the budget as stale", () => {
    const srcDir = tree({ "lib/data/big.ts": lines(5) });
    const r = runSize({
      srcDir,
      max: 10,
      allow: { "lib/data/big.ts": 12 },
      exempt: new Set(),
    });
    assert.equal(r.stale.length, 1);
    assert.match(r.stale[0].why, /within the budget/);
  });

  it("marks an allowance for a missing file as stale", () => {
    const srcDir = tree({ "lib/a.ts": lines(1) });
    const r = runSize({
      srcDir,
      max: 10,
      allow: { "lib/gone.ts": 12 },
      exempt: new Set(),
    });
    assert.equal(r.stale.length, 1);
    assert.equal(r.stale[0].file, "lib/gone.ts");
  });

  it("ignores tests and exempt files", () => {
    const srcDir = tree({
      "components/Foo.test.tsx": lines(50),
      "lib/tokens.generated.ts": lines(50),
    });
    const r = runSize({
      srcDir,
      max: 10,
      allow: {},
      exempt: new Set(["lib/tokens.generated.ts"]),
    });
    assert.deepEqual(r.failing, []);
    assert.deepEqual(r.stale, []);
  });

  it("exempts the copy catalog files only, not the provider or merge file", () => {
    const srcDir = tree({
      "lib/i18n/copy/common.ts": lines(50),
      "lib/i18n/index.tsx": lines(50),
      "lib/i18n/messages.ts": lines(50),
    });
    const r = runSize({
      srcDir,
      max: 10,
      allow: {},
      exempt: new Set(),
    });
    assert.deepEqual(r.failing.map((f) => f.file).sort(), [
      "lib/i18n/index.tsx",
      "lib/i18n/messages.ts",
    ]);
  });
});
