import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { rowKeyActivates } from "./row-key-activates";

const row = { closest: () => null };
const nestedButton = { closest: () => nestedButton };
const textInsideNestedButton = { closest: () => nestedButton };

describe("rowKeyActivates", () => {
  it("activates on Enter", () => {
    assert.equal(
      rowKeyActivates({ key: "Enter", target: row, currentTarget: row }),
      true,
    );
  });

  it("activates on Space", () => {
    assert.equal(
      rowKeyActivates({ key: " ", target: row, currentTarget: row }),
      true,
    );
  });

  it("ignores every other key", () => {
    for (const key of ["Tab", "Escape", "ArrowDown", "a", "Spacebar"]) {
      assert.equal(
        rowKeyActivates({ key, target: row, currentTarget: row }),
        false,
        `${key} must not activate the row`,
      );
    }
  });

  it("ignores Enter and Space from a nested button", () => {
    for (const key of ["Enter", " "]) {
      assert.equal(
        rowKeyActivates({
          key,
          target: nestedButton,
          currentTarget: row,
        }),
        false,
        `${key} from the row's own button must not activate the row`,
      );
    }
  });

  it("ignores events from content inside a nested button", () => {
    assert.equal(
      rowKeyActivates({
        key: "Enter",
        target: textInsideNestedButton,
        currentTarget: row,
      }),
      false,
    );
  });

  it("still activates when the event target is the row itself", () => {
    assert.equal(
      rowKeyActivates({ key: "Enter", target: row, currentTarget: row }),
      true,
    );
  });
});
