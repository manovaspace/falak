import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  staffAddDefaults,
  staffAddSchema,
  toAddEmployeeInput,
} from "./staff-form";

describe("staffAddSchema", () => {
  it("requires a non-blank name", () => {
    const invalid = staffAddSchema.safeParse({
      name: "   ",
      position: "Cashier",
      level: "2",
    });
    assert.equal(invalid.success, false);

    const valid = staffAddSchema.safeParse({
      name: "Ali",
      position: "",
      level: "1",
    });
    assert.equal(valid.success, true);
  });
});

describe("staffAddDefaults and toAddEmployeeInput", () => {
  it("seeds level 1 and maps valid fields with fallback level 1", () => {
    assert.deepEqual(staffAddDefaults(), {
      name: "",
      position: "",
      level: "1",
    });
    assert.deepEqual(
      toAddEmployeeInput({
        name: "  Ali  ",
        position: "Cashier",
        level: "",
      }),
      { name: "Ali", position: "Cashier", level: 1 },
    );
    assert.deepEqual(
      toAddEmployeeInput({
        name: "Sara",
        position: "Lead",
        level: "3",
      }),
      { name: "Sara", position: "Lead", level: 3 },
    );
  });
});
