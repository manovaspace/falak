import assert from "node:assert/strict";
import { describe, it } from "node:test";
import type { Member } from "@falak/core/api/generated";
import {
  buildInvitePrefill,
  memberPickerOptions,
} from "./party-detail-options";

describe("buildInvitePrefill", () => {
  it("returns nothing without a party or without invitable tiers", () => {
    assert.equal(buildInvitePrefill(undefined, ["member"]), undefined);
    assert.equal(buildInvitePrefill({ mobile: "0912" }, []), undefined);
  });

  it("opens by phone when the party has a mobile number", () => {
    assert.deepEqual(
      buildInvitePrefill({ mobile: "0912", email: "a@b.co" }, ["member"]),
      { channel: "phone", contact: "0912", tier: "member", role: "" },
    );
  });

  it("falls back to email when there is no mobile number", () => {
    assert.deepEqual(
      buildInvitePrefill({ mobile: null, email: "a@b.co" }, ["member"]),
      { channel: "email", contact: "a@b.co", tier: "member", role: "" },
    );
  });

  it("returns nothing when the party has neither contact", () => {
    assert.equal(
      buildInvitePrefill({ mobile: null, email: null }, ["member"]),
      undefined,
    );
  });

  it("defaults to the member tier when it is invitable, else the first tier", () => {
    assert.equal(
      buildInvitePrefill({ mobile: "0912" }, ["admin", "member"])?.tier,
      "member",
    );
    assert.equal(
      buildInvitePrefill({ mobile: "0912" }, ["admin", "owner"])?.tier,
      "admin",
    );
  });
});

describe("memberPickerOptions", () => {
  const ACTIVE = {
    subject: "sub-1",
    status: "active",
    display_name: "Sara",
    phone: "0912",
    email: "s@x.co",
  } as Member;
  const INACTIVE = {
    subject: "sub-2",
    status: "inactive",
    display_name: "Old",
  } as Member;

  it("keeps only active members", () => {
    const options = memberPickerOptions([ACTIVE, INACTIVE], "en");
    assert.deepEqual(
      options.map((o) => o.id),
      ["sub-1"],
    );
  });

  it("labels each option with the display name and details it by phone first", () => {
    assert.deepEqual(memberPickerOptions([ACTIVE], "en"), [
      { id: "sub-1", label: "Sara", detail: "0912" },
    ]);
  });

  it("falls back from phone to email to subject for the detail line", () => {
    const noPhone = { ...ACTIVE, phone: null } as Member;
    const noContact = { ...ACTIVE, phone: null, email: null } as Member;
    assert.equal(memberPickerOptions([noPhone], "en")[0]?.detail, "s@x.co");
    assert.equal(memberPickerOptions([noContact], "en")[0]?.detail, "sub-1");
  });

  it("returns an empty list for no members", () => {
    assert.deepEqual(memberPickerOptions([], "en"), []);
  });
});
