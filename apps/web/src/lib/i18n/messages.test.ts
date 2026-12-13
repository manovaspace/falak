import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";
import { copyAreas, messages } from "./messages";

type Area = { fa: Record<string, string>; en: Record<string, string> };
const areas = copyAreas as unknown as Record<string, Area>;
const fa = messages.fa as Record<string, string>;
const en = messages.en as Record<string, string>;

const copyDir = path.join(__dirname, "copy");
const kebabToCamel = (name: string) =>
  name.replace(/-([a-z])/g, (_, c: string) => c.toUpperCase());

describe("copy catalog areas", () => {
  it("lists every file in lib/i18n/copy/ in copyAreas, and no other", () => {
    const files = fs
      .readdirSync(copyDir)
      .filter((f) => f.endsWith(".ts"))
      .map((f) => kebabToCamel(f.replace(/\.ts$/, "")))
      .sort();
    assert.deepEqual(files, Object.keys(areas).sort());
  });

  it("gives every area the same keys in fa and en", () => {
    for (const [name, area] of Object.entries(areas)) {
      assert.deepEqual(
        Object.keys(area.fa).sort(),
        Object.keys(area.en).sort(),
        `${name}: fa and en keys differ`,
      );
    }
  });

  it("puts no key in two areas", () => {
    const owner = new Map<string, string>();
    for (const [name, area] of Object.entries(areas)) {
      for (const key of Object.keys(area.fa)) {
        assert.ok(
          !owner.has(key),
          `${key} is in ${owner.get(key)} and ${name}`,
        );
        owner.set(key, name);
      }
    }
  });
});

describe("merged messages", () => {
  it("has the same key set in fa and en", () => {
    assert.deepEqual(Object.keys(fa).sort(), Object.keys(en).sort());
  });

  it("has non-empty Persian and English copy for every key", () => {
    for (const key of Object.keys(en)) {
      const faValue = fa[key];
      const enValue = en[key];
      assert.equal(typeof faValue, "string", `fa.${key}`);
      assert.ok((faValue?.length ?? 0) > 0, `fa.${key} must not be empty`);
      assert.equal(typeof enValue, "string", `en.${key}`);
      assert.ok((enValue?.length ?? 0) > 0, `en.${key} must not be empty`);
    }
  });
});
