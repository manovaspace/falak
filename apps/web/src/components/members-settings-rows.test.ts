import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

function read(relPath: string): string {
  const fullPath = path.resolve(__dirname, relPath);
  return fs.readFileSync(fullPath, "utf8");
}

describe("members and settings row migration", () => {
  it("uses RowList and Row in MemberListTable and MemberListItems", () => {
    const page = read("../features/org/members/MemberListTable.tsx");
    assert.ok(
      page.includes("<RowList"),
      "MemberListTable must render mobile items in RowList",
    );
    assert.ok(
      !page.includes(
        'className="m-0 grid list-none divide-y divide-border p-0"',
      ),
      "MemberListTable must not use legacy divide-y ul",
    );

    const items = read("../features/org/members/MemberListItems.tsx");
    assert.ok(items.includes("<Row"), "MemberCard must render a Row");
    assert.ok(
      !items.includes('className="grid gap-3 p-4"'),
      "MemberCard must not use legacy card li wrapper",
    );
  });

  it("uses RowList and Row in PendingInvites", () => {
    const invites = read("../features/org/members/PendingInvites.tsx");
    assert.ok(
      invites.includes("<RowList"),
      "PendingInvites must render invites in RowList",
    );
    assert.ok(
      invites.includes("<Row"),
      "PendingInvites must render invite rows using Row",
    );
    assert.ok(
      !invites.includes("border border-border bg-card"),
      "PendingInvites must not wrap invites in individual bordered cards",
    );
  });

  it("uses RowList and Row in AuditPage", () => {
    const audit = read("../features/org/settings/AuditPage.tsx");
    assert.ok(
      audit.includes("<RowList"),
      "AuditPage must render mobile entries in RowList",
    );
    assert.ok(
      audit.includes("<Row"),
      "AuditPage must render mobile entry rows using Row",
    );
    assert.ok(
      !audit.includes(
        'className="m-0 grid list-none divide-y divide-border p-0"',
      ),
      "AuditPage must not use legacy divide-y ul",
    );
  });

  it("uses RowList and Row in RolesPage", () => {
    const roles = read("../features/org/settings/RolesPage.tsx");
    assert.ok(
      roles.includes("<RowList"),
      "RolesPage must render mobile roles in RowList",
    );
    assert.ok(
      roles.includes("<Row"),
      "RolesPage must render mobile role rows using Row",
    );
    assert.ok(
      !roles.includes(
        'className="m-0 grid list-none divide-y divide-border p-0"',
      ),
      "RolesPage must not use legacy divide-y ul",
    );
  });
});
