import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

describe("Dialog confirmation tone styling", () => {
  const dialogPath = path.resolve(__dirname, "./Dialog.tsx");
  const content = fs.readFileSync(dialogPath, "utf-8");

  it("uses semantic destructive tokens for danger tone instead of undefined classes", () => {
    assert.ok(
      content.includes("bg-destructive") &&
        content.includes("text-destructive-foreground"),
      "Confirm button with danger tone must use bg-destructive and text-destructive-foreground",
    );
    assert.ok(
      !content.includes("bg-danger hover:bg-danger/90 text-white"),
      "Confirm button must not use undefined bg-danger classes",
    );
  });

  it("styles danger icon container with semantic destructive tokens", () => {
    assert.ok(
      content.includes("bg-destructive/10 text-destructive"),
      "Danger icon container must use bg-destructive/10 text-destructive",
    );
  });
});
