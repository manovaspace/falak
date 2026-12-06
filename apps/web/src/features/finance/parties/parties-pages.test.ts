import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

function readWeb(relPath: string) {
  return fs.readFileSync(path.resolve(__dirname, relPath), "utf-8");
}

const partiesPage = readWeb("./PartiesDirectoryPage.tsx");
// The party detail sheet is split into the sheet, its sections and dialogs, and
// its hook. Checks read the whole set.
const partyDetail = [
  "./PartyDetailSheet.tsx",
  "./use-party-detail-sheet.ts",
  "./PartyDetailFacts.tsx",
  "./PartyMemberLinkSection.tsx",
  "./PartyRolesSection.tsx",
  "./PartyPaymentDetailsSection.tsx",
  "./PartyDetailDialogs.tsx",
]
  .map((file) => readWeb(file))
  .join("\n");
const inviteDialog = readWeb("../../org/members/InviteMemberDialog.tsx");
const currentAccountsPage = readWeb("../CurrentAccountsPage.tsx");
const currentAccountDetail = readWeb("../CurrentAccountDetailSheet.tsx");

describe("parties directory permission gates", () => {
  it("gates the page read on parties.read and writes on parties.write", () => {
    assert.ok(partiesPage.includes("canReadParties(permissions)"));
    assert.ok(partiesPage.includes("canWriteParties(permissions)"));
    assert.match(
      partiesPage,
      /addAction=\{\s*canWrite\s*\?\s*\{/,
      "addAction must be behind canWrite",
    );
    assert.ok(partiesPage.includes("<AppListPage"));
    assert.equal(partiesPage.includes("FloatingActionButton"), false);
  });

  it("gates payment details on parties.payment_details.manage separately from parties.write", () => {
    assert.ok(
      partyDetail.includes("canManagePartyPaymentDetails(permissions)"),
    );
    assert.ok(partyDetail.includes("canWriteParties(permissions)"));
    assert.ok(partyDetail.includes("canReadSensitivePartyFields(permissions)"));
  });

  it("gates member linking and party invitations separately and forwards party_id", () => {
    assert.ok(partyDetail.includes("canLinkPartyMember(permissions)"));
    assert.ok(partyDetail.includes("canInviteParty(permissions)"));
    assert.ok(partyDetail.includes("partyId={party.id}"));
    assert.ok(inviteDialog.includes("party_id: partyId"));
  });

  it("uses the shared PartyStatusToggle confirmation control on party detail", () => {
    assert.ok(partyDetail.includes("<PartyStatusToggle"));
  });
});

describe("current accounts permission gates and derived read-only view", () => {
  it("gates both the list and detail on finance.entries.read", () => {
    assert.ok(
      currentAccountsPage.includes("canReadCurrentAccounts(permissions)"),
    );
    assert.ok(currentAccountsPage.includes("<AppListPage"));
    assert.equal(currentAccountsPage.includes("FloatingActionButton"), false);
    assert.equal(currentAccountsPage.includes("addAction="), false);
    assert.ok(currentAccountDetail.includes("currentAccountDirectionLabelKey"));
    assert.ok(
      currentAccountDetail.includes("currentAccountMovementKindLabelKey"),
    );
  });
});
