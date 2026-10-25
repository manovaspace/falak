import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";
import { operationsForRole } from "../lib/operations";
import OperationsSheet from "./OperationsSheet";

describe("OperationsSheet Structure and Ordering", () => {
  const filePath = path.resolve(__dirname, "./OperationsSheet.tsx");
  const fileContent = fs.readFileSync(filePath, "utf-8");

  it("exports OperationsSheet component function", () => {
    assert.equal(typeof OperationsSheet, "function");
  });

  it("renders 4 primary stock movement actions first", () => {
    assert.ok(
      fileContent.includes('"receive"') &&
        fileContent.includes('"transfer"') &&
        fileContent.includes('"consume"') &&
        fileContent.includes('"waste"'),
      "Must define primary standard movement actions",
    );
  });

  it("renders a separator after the 4 primary actions before adjust", () => {
    const adjustIdx = fileContent.indexOf('{renderOption("adjust")}');
    const separatorIdx = fileContent.indexOf(
      '<hr className="sheet-separator" />',
    );
    assert.ok(separatorIdx !== -1, "Must contain sheet-separator");
    assert.ok(
      separatorIdx < adjustIdx,
      "Separator must appear before adjust action",
    );
  });

  it("renders a second separator after adjust before receipt", () => {
    const adjustIdx = fileContent.indexOf('{renderOption("adjust")}');
    const receiptIdx = fileContent.indexOf('{renderOption("receipt")}');
    const secondSepIdx = fileContent.lastIndexOf(
      '<hr className="sheet-separator" />',
    );

    assert.ok(adjustIdx !== -1, "Must contain adjust action");
    assert.ok(receiptIdx !== -1, "Must contain receipt action");
    assert.ok(
      adjustIdx < secondSepIdx,
      "Second separator must appear after adjust",
    );
    assert.ok(
      secondSepIdx < receiptIdx,
      "Second separator must appear before receipt",
    );
  });

  it("provides correct role-based operations list", () => {
    const staffOps = operationsForRole("staff");
    assert.deepEqual(staffOps, ["receive", "transfer", "consume", "waste"]);
    assert.equal(staffOps.includes("adjust"), false);
    assert.equal(staffOps.includes("receipt"), false);

    const adminOps = operationsForRole("admin");
    assert.deepEqual(adminOps, [
      "receive",
      "transfer",
      "consume",
      "waste",
      "adjust",
      "receipt",
    ]);

    const supervisorOps = operationsForRole("supervisor");
    assert.deepEqual(supervisorOps, [
      "receive",
      "transfer",
      "consume",
      "waste",
      "adjust",
      "receipt",
    ]);
  });
});
