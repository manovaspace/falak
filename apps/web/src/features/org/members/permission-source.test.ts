import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

const dir = __dirname;
const files = fs
  .readdirSync(dir)
  .filter((file) => file.endsWith(".tsx") && !file.endsWith(".test.tsx"));

describe("org member screens use the capability manifest", () => {
  for (const file of files) {
    it(`${file} does not read session permissions directly`, () => {
      const source = fs.readFileSync(path.join(dir, file), "utf8");
      assert.equal(source.includes("usePermissions"), false, file);
    });
  }
});
