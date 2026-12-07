import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { canOf } from "./capabilities";
import {
  CURRENT_ACCOUNT_DIRECTIONS,
  canInviteParty,
  canLinkPartyMember,
  canManagePartyPaymentDetails,
  canReadCurrentAccounts,
  canReadParties,
  canReadSensitivePartyFields,
  canWriteParties,
  currentAccountBalanceToman,
  currentAccountDirectionLabelKey,
  currentAccountMovementKindLabelKey,
  formatPartySensitiveValue,
  PARTY_PAYMENT_DETAIL_KINDS,
  PARTY_ROLES,
  validatePartyInput,
  validatePartyPaymentDetailInput,
  validatePartyRoleWindow,
} from "./party-rules";

describe("party and current account permission gates", () => {
  it("gates party reads, writes, payment-detail management, sensitive reads, member linking and invitations", () => {
    const empty = canOf([]);
    assert.equal(canReadParties(empty), false);
    assert.equal(canWriteParties(empty), false);
    assert.equal(canManagePartyPaymentDetails(empty), false);
    assert.equal(canReadSensitivePartyFields(empty), false);
    assert.equal(canLinkPartyMember(empty), false);
    assert.equal(canInviteParty(empty), false);
    assert.equal(canReadCurrentAccounts(empty), false);

    const writerOnly = canOf(["parties.read", "parties.write"]);
    assert.equal(canReadParties(writerOnly), true);
    assert.equal(canWriteParties(writerOnly), true);
    assert.equal(canManagePartyPaymentDetails(writerOnly), false);
    assert.equal(canLinkPartyMember(writerOnly), false);

    const manager = canOf([
      "parties.read",
      "parties.write",
      "parties.payment_details.manage",
      "parties.sensitive.read",
      "iam.members.invite",
      "finance.entries.read",
    ]);
    assert.equal(canManagePartyPaymentDetails(manager), true);
    assert.equal(canReadSensitivePartyFields(manager), true);
    assert.equal(canLinkPartyMember(manager), true);
    assert.equal(canInviteParty(manager), true);
    assert.equal(canReadCurrentAccounts(manager), true);
  });
});

describe("party and current-account domain rules", () => {
  it("exposes closed roles, payment-detail kinds, and current-account directions", () => {
    assert.equal(PARTY_ROLES.length, 7);
    assert.equal(PARTY_PAYMENT_DETAIL_KINDS.length, 3);
    assert.equal(CURRENT_ACCOUNT_DIRECTIONS.length, 3);
    assert.equal(
      currentAccountDirectionLabelKey("business_owes"),
      "currentAccountBusinessOwes",
    );
    assert.equal(
      currentAccountDirectionLabelKey("party_owes"),
      "currentAccountPartyOwes",
    );
    assert.equal(
      currentAccountDirectionLabelKey("settled"),
      "currentAccountSettled",
    );
    assert.equal(
      currentAccountMovementKindLabelKey("paid_from_personal_account"),
      "currentAccountMovePaidPersonal",
    );
  });

  it("validates party creation, role date windows, and immutable payment details", () => {
    assert.ok(
      validatePartyInput({ kind: "person", displayName: "   " }).displayName,
    );
    assert.deepEqual(
      validatePartyInput({ kind: "person", displayName: "علی" }),
      {},
    );

    assert.ok(
      validatePartyRoleWindow({
        role: "staff",
        since: "2026-12-01",
        until: "2026-11-01",
      }).until,
    );
    assert.deepEqual(
      validatePartyRoleWindow({
        role: "supplier",
        since: "2026-11-01",
        until: "2026-12-01",
      }),
      {},
    );

    assert.ok(
      validatePartyPaymentDetailInput({ kind: "card", value: "1234" }).value,
    );
    assert.deepEqual(
      validatePartyPaymentDetailInput({
        kind: "card",
        value: "6104337812345678",
      }),
      {},
    );
    assert.ok(
      validatePartyPaymentDetailInput({ kind: "iban", value: "123" }).value,
    );
  });

  it("masks sensitive identifiers without parties.sensitive.read and converts current account balance", () => {
    assert.equal(
      formatPartySensitiveValue("6104337812345678", false),
      "****5678",
    );
    assert.equal(
      formatPartySensitiveValue("6104337812345678", true),
      "6104337812345678",
    );
    assert.equal(currentAccountBalanceToman("45000000"), 4_500_000);
  });
});
