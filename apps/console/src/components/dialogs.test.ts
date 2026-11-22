import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

describe("Staff Console Dialogs Reason Validation", () => {
  it("ChangeSubscriptionDialog requires reason >= 3 characters", () => {
    const filePath = path.resolve(
      __dirname,
      "./tenants/ChangeSubscriptionDialog.tsx",
    );
    const content = fs.readFileSync(filePath, "utf-8");

    assert.ok(
      content.includes("trimmedReason.length < 3") ||
        content.includes("reason.trim().length < 3"),
      "ChangeSubscriptionDialog must validate reason length >= 3",
    );
    assert.ok(
      content.includes(
        "disabled={mutation.isPending || reason.trim().length < 3}",
      ),
      "Submit button must be disabled when reason is under 3 characters",
    );
  });

  it("OverrideLimitsDialog requires reason >= 3 characters", () => {
    const filePath = path.resolve(
      __dirname,
      "./tenants/OverrideLimitsDialog.tsx",
    );
    const content = fs.readFileSync(filePath, "utf-8");

    assert.ok(
      content.includes("trimmedReason.length < 3") ||
        content.includes("reason.trim().length < 3"),
      "OverrideLimitsDialog must validate reason length >= 3",
    );
    assert.ok(
      content.includes(
        "disabled={mutation.isPending || reason.trim().length < 3}",
      ),
      "Submit button must be disabled when reason is under 3 characters",
    );
  });

  it("ToggleModuleDialog requires reason >= 3 characters and blocks not_in_plan", () => {
    const filePath = path.resolve(
      __dirname,
      "./tenants/ToggleModuleDialog.tsx",
    );
    const content = fs.readFileSync(filePath, "utf-8");

    assert.ok(
      content.includes("trimmedReason.length < 3") ||
        content.includes("reason.trim().length < 3"),
      "ToggleModuleDialog must validate reason length >= 3",
    );
    assert.ok(
      content.includes(
        "disabled={mutation.isPending || reason.trim().length < 3}",
      ),
      "Submit button must be disabled when reason is under 3 characters",
    );
    assert.ok(
      content.includes("isNotInPlan"),
      "ToggleModuleDialog must handle not_in_plan state separately",
    );
  });

  it("UserStateDialog requires reason >= 3 characters before disable or enable", () => {
    const filePath = path.resolve(__dirname, "./users/UserStateDialog.tsx");
    const content = fs.readFileSync(filePath, "utf-8");

    assert.ok(
      content.includes("trimmedReason.length < 3") ||
        content.includes("reason.trim().length < 3"),
      "UserStateDialog must validate reason length >= 3",
    );
    assert.ok(
      content.includes(
        "disabled={mutation.isPending || reason.trim().length < 3}",
      ),
      "Submit button must be disabled when reason is under 3 characters",
    );
  });

  it("ResolveRequestDialog requires reason >= 3 characters", () => {
    const filePath = path.resolve(
      __dirname,
      "./requests/ResolveRequestDialog.tsx",
    );
    const content = fs.readFileSync(filePath, "utf-8");

    assert.ok(
      content.includes("trimmedReason.length < 3") ||
        content.includes("reason.trim().length < 3"),
      "ResolveRequestDialog must validate reason length >= 3",
    );
    assert.ok(
      content.includes(
        "disabled={mutation.isPending || reason.trim().length < 3}",
      ),
      "Submit button must be disabled when reason is under 3 characters",
    );
  });
});

describe("Design System & Neutral Theme Conformance", () => {
  it("components do not use raw hex colors or inline styles", () => {
    const dir = path.resolve(__dirname, ".");
    const files: string[] = [];

    function collect(current: string) {
      for (const entry of fs.readdirSync(current, { withFileTypes: true })) {
        const full = path.join(current, entry.name);
        if (entry.isDirectory()) collect(full);
        else if (
          (entry.name.endsWith(".tsx") || entry.name.endsWith(".ts")) &&
          !entry.name.includes(".test.")
        ) {
          files.push(full);
        }
      }
    }
    collect(dir);

    for (const file of files) {
      const code = fs.readFileSync(file, "utf-8");
      assert.ok(
        !code.includes("style="),
        `File ${path.basename(file)} must not use inline style=`,
      );
      const hexMatches = code.match(/#[0-9a-fA-F]{6}/g);
      assert.ok(
        !hexMatches || hexMatches.length === 0,
        `File ${path.basename(file)} must not contain raw hex colors: ${hexMatches}`,
      );
    }
  });
});
