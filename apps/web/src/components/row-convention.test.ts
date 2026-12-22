import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

const SRC = path.resolve(__dirname, "..");

function sourceFiles(dir: string): string[] {
  return (fs.readdirSync(dir, { recursive: true }) as string[])
    .map((entry) => path.join(dir, entry))
    .filter(
      (file) =>
        /\.tsx$/.test(file) &&
        !/\.test\.tsx$/.test(file) &&
        fs.statSync(file).isFile(),
    );
}

describe("list row convention", () => {
  it("does not use the chevron prop on Row components", () => {
    const offenders: string[] = [];
    for (const file of [
      ...sourceFiles(path.join(SRC, "features")),
      ...sourceFiles(path.join(SRC, "components")),
    ]) {
      const text = fs.readFileSync(file, "utf8");
      if (/<Row\b[^>]*\bchevron\b/.test(text)) {
        offenders.push(path.relative(SRC, file));
      }
    }
    assert.deepEqual(offenders, []);
  });
});
