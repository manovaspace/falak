import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

// Source-level checks: the sheet portal produces no server markup, so the
// wiring of the header actions and the view state is asserted on the source.
function read(relPath: string) {
  return fs.readFileSync(path.resolve(__dirname, relPath), "utf-8");
}

describe("ExpenseDetailDialog markup wiring", () => {
  const dialog = read("./ExpenseDetailDialog.tsx");

  it("ExpenseDialogBody takes view as a prop", () => {
    assert.match(
      dialog,
      /export function ExpenseDialogBody\(\{[^}]*\bview\b[^}]*\}: ExpenseDialogBodyProps\)/s,
      "ExpenseDialogBody must destructure view from its props",
    );
    assert.match(
      dialog,
      /export type ExpenseDialogBodyProps = \{[\s\S]*?\bview: ExpenseDialogView;/,
      "ExpenseDialogBodyProps must declare view",
    );
  });

  it("ExpenseDetailDialog holds the view state", () => {
    assert.match(
      dialog,
      /const \[view, setView\] = useState<ExpenseDialogView>\(\{ kind: "detail" \}\);/,
      "view state must live in ExpenseDetailDialog",
    );
    assert.ok(
      dialog.includes("view={view}"),
      "ExpenseDialogBody must receive the view from ExpenseDetailDialog",
    );
  });

  it("edit and history actions use IconButton with translated labels", () => {
    assert.match(
      dialog,
      /<IconButton[\s\S]*?icon="edit"[\s\S]*?label=\{t\("expenseEdit"\)\}/,
      'edit action must be an IconButton labelled with t("expenseEdit")',
    );
    assert.match(
      dialog,
      /<IconButton[\s\S]*?icon="history"[\s\S]*?label=\{t\("expenseHistory"\)\}/,
      'history action must be an IconButton labelled with t("expenseHistory")',
    );
  });

  it('has no size="icon" Button in the header', () => {
    assert.ok(
      !dialog.includes('size="icon"'),
      'header controls must not use a size="icon" Button',
    );
    assert.ok(
      !dialog.includes("<Button"),
      "ExpenseDetailDialog must not render a raw Button in the header",
    );
  });
});
