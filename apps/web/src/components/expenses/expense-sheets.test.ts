import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

function read(relPath: string): string {
  const fullPath = path.resolve(__dirname, relPath);
  return fs.readFileSync(fullPath, "utf8");
}

describe("expense sheets footer standard", () => {
  it("VoidPaymentSheet uses the full variant with a footer and the kit Textarea", () => {
    const sheet = read("../VoidPaymentSheet.tsx");
    assert.ok(
      sheet.includes('variant="full"'),
      "VoidPaymentSheet must use variant full",
    );
    assert.ok(
      !sheet.includes('variant="modal"'),
      "VoidPaymentSheet must not use variant modal",
    );
    assert.ok(
      sheet.includes("footer={"),
      "VoidPaymentSheet must pass actions through the footer prop",
    );
    assert.ok(
      sheet.includes("@manovaspace/ui/experimental"),
      "VoidPaymentSheet must import Textarea from @manovaspace/ui/experimental",
    );
    assert.ok(
      !sheet.includes("<textarea"),
      "VoidPaymentSheet must not render a raw textarea",
    );
    assert.ok(
      !sheet.includes(
        "bg-card text-foreground placeholder:text-muted-foreground",
      ),
      "VoidPaymentSheet must not keep the raw textarea class string",
    );
  });

  it("ExpenseCategoryDialog uses the full variant with a footer linked to its form", () => {
    const dialog = read("ExpenseCategoryDialog.tsx");
    assert.ok(
      dialog.includes('variant="full"'),
      "ExpenseCategoryDialog must use variant full",
    );
    assert.ok(
      dialog.includes("footer={"),
      "ExpenseCategoryDialog must pass actions through the footer prop",
    );
    assert.ok(
      dialog.includes('form="expense-category-form"'),
      "ExpenseCategoryDialog save button must target the form by id",
    );
    assert.ok(
      !dialog.includes("<textarea"),
      "ExpenseCategoryDialog must not render a raw textarea",
    );
    assert.ok(
      !dialog.includes(
        "bg-card text-foreground placeholder:text-muted-foreground",
      ),
      "ExpenseCategoryDialog must not keep the raw textarea class string",
    );
  });
});
