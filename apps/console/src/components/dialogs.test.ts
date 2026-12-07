import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";
import { canSubmitPlanForm, parseNullableLimit } from "./plans/PlanFormDialog";
import { modulesDisabledOnPlanChange } from "./tenants/ChangeSubscriptionDialog";
import { canSubmitTenantStateChange } from "./tenants/SuspendTenantDialog";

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

  it("SuspendTenantDialog requires exact tenant name and reason >= 3 characters", () => {
    assert.equal(
      canSubmitTenantStateChange("Fryto", "Fryto", "suspension reason"),
      true,
    );
    assert.equal(
      canSubmitTenantStateChange("Wrong", "Fryto", "suspension reason"),
      false,
    );
    assert.equal(canSubmitTenantStateChange("Fryto", "Fryto", "ab"), false);
    assert.equal(canSubmitTenantStateChange("", "", "valid reason"), false);
  });

  it("PlanFormDialog validates plan key, names, limits, and reason >= 3 characters", () => {
    assert.equal(parseNullableLimit(""), null);
    assert.equal(parseNullableLimit("25"), 25);
    assert.equal(Number.isNaN(parseNullableLimit("-1")), true);

    assert.equal(
      canSubmitPlanForm({
        isEdit: false,
        key: "growth",
        nameFa: "رشد",
        nameEn: "Growth",
        reason: "launch growth tier",
        limits: {
          seats: "20",
          activeItems: "",
          expensesPerMonth: "500",
          storageBytes: "",
        },
      }),
      true,
    );

    assert.equal(
      canSubmitPlanForm({
        isEdit: false,
        key: "Bad Key!",
        nameFa: "رشد",
        nameEn: "Growth",
        reason: "launch growth tier",
        limits: {
          seats: "",
          activeItems: "",
          expensesPerMonth: "",
          storageBytes: "",
        },
      }),
      false,
    );

    assert.equal(
      canSubmitPlanForm({
        isEdit: true,
        key: "growth",
        nameFa: "رشد",
        nameEn: "Growth",
        reason: "no",
        limits: {
          seats: "",
          activeItems: "",
          expensesPerMonth: "",
          storageBytes: "",
        },
      }),
      false,
    );
  });

  it("RetirePlanDialog requires reason >= 3 characters", () => {
    const filePath = path.resolve(__dirname, "./plans/RetirePlanDialog.tsx");
    const content = fs.readFileSync(filePath, "utf-8");

    assert.ok(
      content.includes("trimmedReason.length < 3") ||
        content.includes("reason.trim().length < 3"),
      "RetirePlanDialog must validate reason length >= 3",
    );
    assert.ok(
      content.includes(
        "disabled={mutation.isPending || reason.trim().length < 3}",
      ),
      "Submit button must be disabled when reason is under 3 characters",
    );
  });

  it("ChangeSubscriptionDialog downgrade preview lists enabled modules missing from target plan", () => {
    const currentModules = [
      { key: "inventory", state: "enabled" },
      { key: "finance", state: "enabled" },
      { key: "people", state: "available" },
    ];
    assert.deepEqual(
      modulesDisabledOnPlanChange(currentModules, ["inventory"]),
      ["finance"],
    );
    assert.deepEqual(
      modulesDisabledOnPlanChange(currentModules, [
        "inventory",
        "finance",
        "people",
      ]),
      [],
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
