import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { OpsApiError } from "@falak/core";
import type { Member, MemberInvite } from "@falak/core/api/generated";
import { messages } from "./i18n";
import {
  contactForDisplay,
  contactText,
  DEFAULT_MEMBER_FILTER,
  filterMembers,
  invitableTiers,
  inviteContact,
  inviteLinkFor,
  inviteState,
  inviteTier,
  isPendingInvite,
  isValidInviteEmail,
  type MemberFilter,
  memberDisplayName,
  memberErrorKey,
  memberFilterCount,
  memberListPlan,
  memberRowActions,
  memberSearchText,
  paginateMembers,
  resendNeedsRole,
  sortPendingInvites,
  systemRoleLabelKey,
  tierChangeOptions,
} from "./members";

function member(overrides: Partial<Member> = {}): Member {
  return {
    subject: "11111111-2222-3333-4444-555555555555",
    display_name: "",
    tier: "member",
    status: "active",
    joined_at: "2026-11-01T00:00:00Z",
    roles: [],
    ...overrides,
  };
}

function invite(overrides: Partial<MemberInvite> = {}): MemberInvite {
  return {
    id: "invite-1",
    phone: "+989121234567",
    status: "pending",
    ...overrides,
  };
}

const OWNER_SUBJECT = "owner-subject";

describe("systemRoleLabelKey", () => {
  it("maps each of the nine system roles to its label key", () => {
    assert.equal(systemRoleLabelKey("owner"), "roleOwner");
    assert.equal(systemRoleLabelKey("admin"), "admin");
    assert.equal(systemRoleLabelKey("developer"), "developer");
    assert.equal(systemRoleLabelKey("site_manager"), "roleSiteManager");
    assert.equal(systemRoleLabelKey("accountant"), "roleAccountant");
    assert.equal(systemRoleLabelKey("cashier"), "roleCashier");
    assert.equal(systemRoleLabelKey("supervisor"), "supervisor");
    assert.equal(systemRoleLabelKey("staff"), "staff");
    assert.equal(systemRoleLabelKey("mcp_user"), "roleMcpUser");
  });

  it("ignores case and surrounding spaces", () => {
    assert.equal(systemRoleLabelKey("  Developer "), "developer");
    assert.equal(systemRoleLabelKey("SUPERVISOR"), "supervisor");
    assert.equal(systemRoleLabelKey("Owner"), "roleOwner");
  });

  it("returns null for a custom role or an unknown name", () => {
    assert.equal(systemRoleLabelKey("Warehouse lead"), null);
    assert.equal(systemRoleLabelKey("system_admin"), null);
    assert.equal(systemRoleLabelKey(""), null);
  });
});

describe("invitableTiers", () => {
  it("offers every tier to an owner", () => {
    assert.deepEqual(invitableTiers("owner"), ["member", "admin", "owner"]);
  });

  it("offers only the member tier to an admin", () => {
    assert.deepEqual(invitableTiers("admin"), ["member"]);
  });

  it("offers nothing to a plain member or an unknown caller", () => {
    assert.deepEqual(invitableTiers("member"), []);
    assert.deepEqual(invitableTiers(null), []);
  });
});

describe("tierChangeOptions", () => {
  it("lets an owner move a member to either other tier", () => {
    assert.deepEqual(tierChangeOptions("owner", "member"), ["admin", "owner"]);
  });

  it("lets an owner change an admin or owner target too", () => {
    assert.deepEqual(tierChangeOptions("owner", "admin"), ["member", "owner"]);
    assert.deepEqual(tierChangeOptions("owner", "owner"), ["member", "admin"]);
  });

  it("gives an admin no tier change, even for a member", () => {
    assert.deepEqual(tierChangeOptions("admin", "member"), []);
    assert.deepEqual(tierChangeOptions("admin", "admin"), []);
  });
});

describe("memberRowActions", () => {
  it("gives an owner every action on an active member", () => {
    assert.deepEqual(
      memberRowActions({
        caller: "owner",
        target: member(),
        self: OWNER_SUBJECT,
      }),
      {
        tierOptions: ["admin", "owner"],
        suspend: true,
        reactivate: false,
        remove: true,
      },
    );
  });

  it("offers reactivate instead of suspend on a suspended member", () => {
    const actions = memberRowActions({
      caller: "owner",
      target: member({ status: "suspended" }),
      self: OWNER_SUBJECT,
    });
    assert.equal(actions.suspend, false);
    assert.equal(actions.reactivate, true);
    assert.equal(actions.remove, true);
  });

  it("lets an admin reactivate a suspended plain member only", () => {
    assert.deepEqual(
      memberRowActions({
        caller: "admin",
        target: member({ status: "suspended" }),
        self: "a-1",
      }),
      { tierOptions: [], suspend: false, reactivate: true, remove: true },
    );
    for (const tier of ["admin", "owner"] as const) {
      const actions = memberRowActions({
        caller: "admin",
        target: member({ tier, status: "suspended" }),
        self: "a-1",
      });
      assert.equal(actions.reactivate, false);
    }
  });

  it("never offers reactivate on the caller's own suspended row", () => {
    const actions = memberRowActions({
      caller: "owner",
      target: member({
        subject: OWNER_SUBJECT,
        tier: "owner",
        status: "suspended",
      }),
      self: OWNER_SUBJECT,
    });
    assert.equal(actions.reactivate, false);
  });

  it("lets an admin suspend or remove a plain member but not change tiers", () => {
    assert.deepEqual(
      memberRowActions({ caller: "admin", target: member(), self: "a-1" }),
      { tierOptions: [], suspend: true, reactivate: false, remove: true },
    );
  });

  it("gives an admin nothing on an admin or owner target", () => {
    for (const tier of ["admin", "owner"] as const) {
      assert.deepEqual(
        memberRowActions({
          caller: "admin",
          target: member({ tier }),
          self: "a-1",
        }),
        { tierOptions: [], suspend: false, reactivate: false, remove: false },
      );
    }
  });

  it("gives a plain member no actions", () => {
    assert.deepEqual(
      memberRowActions({ caller: "member", target: member(), self: "a-1" }),
      { tierOptions: [], suspend: false, reactivate: false, remove: false },
    );
  });

  it("gives nothing on the caller's own row", () => {
    assert.deepEqual(
      memberRowActions({
        caller: "owner",
        target: member({ subject: OWNER_SUBJECT, tier: "owner" }),
        self: OWNER_SUBJECT,
      }),
      { tierOptions: [], suspend: false, reactivate: false, remove: false },
    );
  });
});

describe("inviteLinkFor", () => {
  it("joins the API invite path to the page origin, keeping the fragment", () => {
    assert.equal(
      inviteLinkFor(
        "https://fryto.falak.demo.manova.space",
        "/invite#abc_DEF-123",
      ),
      "https://fryto.falak.demo.manova.space/invite#abc_DEF-123",
    );
  });

  it("keeps an escaped token exactly as the API escaped it", () => {
    assert.equal(
      inviteLinkFor("https://falak.test", "/invite#a%2Fb"),
      "https://falak.test/invite#a%2Fb",
    );
  });

  it("returns null when no invite path came back", () => {
    assert.equal(inviteLinkFor("https://falak.test", undefined), null);
    assert.equal(inviteLinkFor("https://falak.test", null), null);
    assert.equal(inviteLinkFor("https://falak.test", ""), null);
  });

  it("refuses any path that is not the fragment form of the acceptance page", () => {
    assert.equal(inviteLinkFor("https://falak.test", "/team"), null);
    assert.equal(inviteLinkFor("https://falak.test", "/invite#"), null);
    assert.equal(inviteLinkFor("https://falak.test", "/invite"), null);
    assert.equal(inviteLinkFor("https://falak.test", "/invite/abc"), null);
    assert.equal(
      inviteLinkFor("https://falak.test", "/invite/abc#token"),
      null,
    );
    assert.equal(
      inviteLinkFor("https://falak.test", "//evil.example/invite#x"),
      null,
    );
  });

  it("returns null when the origin is not a URL", () => {
    assert.equal(inviteLinkFor("", "/invite#abc"), null);
  });
});

describe("memberErrorKey", () => {
  const online = { action: "invite" as const, online: true };

  it("maps API codes whatever the message says", () => {
    assert.equal(
      memberErrorKey(
        new OpsApiError(
          "a readable English sentence",
          400,
          undefined,
          "invalid_tier",
        ),
        online,
      ),
      "memberErrorTier",
    );
    assert.equal(
      memberErrorKey(
        new OpsApiError(
          "a readable English sentence",
          400,
          undefined,
          "invalid_contact",
        ),
        online,
      ),
      "memberErrorContact",
    );
    assert.equal(
      memberErrorKey(
        new OpsApiError(
          "a readable English sentence",
          409,
          undefined,
          "last_owner",
        ),
        { action: "suspend", online: true },
      ),
      "memberErrorLastOwnerSuspend",
    );
  });

  it("maps a request that never reached the server by connectivity", () => {
    assert.equal(
      memberErrorKey(new OpsApiError("Failed", 0), {
        action: "tier",
        online: true,
      }),
      "networkError",
    );
    assert.equal(
      memberErrorKey(new OpsApiError("Failed", 0), {
        action: "tier",
        online: false,
      }),
      "offlineError",
    );
    assert.equal(
      memberErrorKey(new TypeError("Failed to fetch"), {
        action: "list",
        online: true,
      }),
      "networkError",
    );
  });

  it("maps a non-API error to the generic member failure", () => {
    assert.equal(
      memberErrorKey(new Error("boom"), online),
      "memberErrorFailed",
    );
  });

  it("maps 401 to a session message", () => {
    assert.equal(
      memberErrorKey(new OpsApiError("authentication failed", 401), online),
      "memberErrorSession",
    );
  });

  it("maps a 403 with the not_owner code to not owner", () => {
    assert.equal(
      memberErrorKey(
        new OpsApiError(
          "only an owner can grant the owner tier",
          403,
          undefined,
          "not_owner",
        ),
        { action: "tier", online: true },
      ),
      "memberErrorNotOwner",
    );
  });

  it("does not pick not owner from the English message alone", () => {
    assert.equal(
      memberErrorKey(
        new OpsApiError("only an owner can grant the owner tier", 403),
        { action: "tier", online: true },
      ),
      "memberErrorForbidden",
    );
  });

  it("maps any other 403 to forbidden", () => {
    assert.equal(
      memberErrorKey(new OpsApiError("insufficient access", 403), {
        action: "remove",
        online: true,
      }),
      "memberErrorForbidden",
    );
  });

  it("maps the last-owner 409 to the copy that fits each action", () => {
    const lastOwner = new OpsApiError("conflict", 409, undefined, "last_owner");
    assert.equal(
      memberErrorKey(lastOwner, { action: "remove", online: true }),
      "lastOwner",
    );
    assert.equal(
      memberErrorKey(lastOwner, { action: "tier", online: true }),
      "memberErrorLastOwnerTier",
    );
    assert.equal(
      memberErrorKey(lastOwner, { action: "suspend", online: true }),
      "memberErrorLastOwnerSuspend",
    );
  });

  it("maps a 409 on an invite to already invited", () => {
    assert.equal(
      memberErrorKey(new OpsApiError("conflict", 409), online),
      "memberErrorAlreadyInvited",
    );
    assert.equal(
      memberErrorKey(new OpsApiError("invite already exists", 409), {
        action: "resend",
        online: true,
      }),
      "memberErrorAlreadyInvited",
    );
  });

  it("maps any other 409 to a state conflict", () => {
    assert.equal(
      memberErrorKey(new OpsApiError("conflict", 409), {
        action: "tier",
        online: true,
      }),
      "memberErrorConflict",
    );
  });

  it("maps an expired invite by its invite_expired code", () => {
    assert.equal(
      memberErrorKey(
        new OpsApiError("gone", 410, undefined, "invite_expired"),
        { action: "resend", online: true },
      ),
      "memberErrorExpired",
    );
  });

  it("maps a missing role to memberErrorRoleRequired", () => {
    assert.equal(
      memberErrorKey(
        new OpsApiError(
          "a member needs a Falak role",
          400,
          undefined,
          "role_required",
        ),
        { action: "invite", online: true },
      ),
      "memberErrorRoleRequired",
    );
  });

  it("maps a full seat count to memberErrorSeatsFull on invite and resend only", () => {
    const full = new OpsApiError("full", 403, undefined, "plan_limit_reached");
    assert.equal(
      memberErrorKey(full, { action: "invite", online: true }),
      "memberErrorSeatsFull",
    );
    assert.equal(
      memberErrorKey(full, { action: "resend", online: true }),
      "memberErrorSeatsFull",
    );
    assert.equal(
      memberErrorKey(full, { action: "tier", online: true }),
      "memberErrorForbidden",
    );
  });

  it("does not pick expired from the English message alone", () => {
    assert.equal(
      memberErrorKey(new OpsApiError("invite expired", 400), {
        action: "resend",
        online: true,
      }),
      "memberErrorInvalid",
    );
  });

  it("maps 429 to rate limited", () => {
    assert.equal(
      memberErrorKey(new OpsApiError("too many requests", 429), online),
      "memberErrorRateLimited",
    );
  });

  it("maps a 404 to not found", () => {
    assert.equal(
      memberErrorKey(new OpsApiError("member not found", 404), {
        action: "suspend",
        online: true,
      }),
      "memberErrorNotFound",
    );
  });

  it("maps a 400 by its contact or tier code", () => {
    assert.equal(
      memberErrorKey(
        new OpsApiError("bad", 400, undefined, "invalid_contact"),
        online,
      ),
      "memberErrorContact",
    );
    assert.equal(
      memberErrorKey(
        new OpsApiError("bad", 400, undefined, "invalid_tier"),
        online,
      ),
      "memberErrorTier",
    );
  });

  it("maps any other 400 to invalid, whatever the message names", () => {
    assert.equal(
      memberErrorKey(
        new OpsApiError("exactly one of email or phone is required", 400),
        online,
      ),
      "memberErrorInvalid",
    );
    assert.equal(
      memberErrorKey(new OpsApiError("bad body", 400), online),
      "memberErrorInvalid",
    );
  });

  it("maps every 5xx, the gateway outage included, to unavailable", () => {
    assert.equal(
      memberErrorKey(new OpsApiError("Orbit Auth is unavailable", 502), online),
      "memberErrorUnavailable",
    );
    assert.equal(
      memberErrorKey(new OpsApiError("internal server error", 500), online),
      "memberErrorUnavailable",
    );
  });

  it("names an unrecognised refusal instead of calling it a failure", () => {
    assert.equal(
      memberErrorKey(new OpsApiError("something new", 418), online),
      "memberErrorRejected",
    );
  });
});

describe("member search and filter plan", () => {
  it("pages the search itself when no tier or status filter is set", () => {
    assert.deepEqual(
      memberListPlan({ search: "", page: 2, filter: DEFAULT_MEMBER_FILTER }),
      { mode: "page", query: { page: 2, page_size: 20 } },
    );
  });

  it("trims the search and sends it as q", () => {
    assert.deepEqual(
      memberListPlan({
        search: "  علی  ",
        page: 1,
        filter: DEFAULT_MEMBER_FILTER,
      }),
      { mode: "page", query: { q: "علی", page: 1, page_size: 20 } },
    );
  });

  it("reads the whole search when a tier filter is set", () => {
    const filter: MemberFilter = { tier: "admin", status: "all" };
    assert.deepEqual(memberListPlan({ search: "ali", page: 3, filter }), {
      mode: "scan",
      q: "ali",
    });
  });

  it("reads the whole search when a status filter is set", () => {
    const filter: MemberFilter = { tier: "all", status: "suspended" };
    assert.deepEqual(memberListPlan({ search: "", page: 1, filter }), {
      mode: "scan",
      q: "",
    });
  });

  it("caps a search at the API limit, counting characters", () => {
    const long = "ا".repeat(250);
    assert.equal(memberSearchText(long).length, 200);
    assert.equal(memberSearchText("  x  "), "x");
  });

  it("counts only the filter groups that are narrowed", () => {
    assert.equal(memberFilterCount(DEFAULT_MEMBER_FILTER), 0);
    assert.equal(memberFilterCount({ tier: "owner", status: "all" }), 1);
    assert.equal(memberFilterCount({ tier: "owner", status: "active" }), 2);
  });
});

describe("filterMembers and paginateMembers", () => {
  const members = [
    member({ subject: "a", tier: "owner", status: "active" }),
    member({ subject: "b", tier: "member", status: "suspended" }),
    member({ subject: "c", tier: "member", status: "active" }),
  ];

  it("filters by tier and status together", () => {
    assert.deepEqual(
      filterMembers(members, { tier: "member", status: "active" }).map(
        (m) => m.subject,
      ),
      ["c"],
    );
    assert.equal(filterMembers(members, DEFAULT_MEMBER_FILTER).length, 3);
  });

  it("slices a page and clamps the page number to the last one", () => {
    const many = Array.from({ length: 45 }, (_, index) =>
      member({ subject: `s-${index}` }),
    );
    const last = paginateMembers(many, 9, 20);
    assert.equal(last.page, 3);
    assert.equal(last.pageCount, 3);
    assert.equal(last.total, 45);
    assert.equal(last.items.length, 5);
    assert.equal(last.items[0]?.subject, "s-40");
  });

  it("returns one empty page for an empty list", () => {
    assert.deepEqual(paginateMembers([], 4, 20), {
      items: [],
      page: 1,
      pageCount: 1,
      total: 0,
    });
  });
});

describe("contactForDisplay", () => {
  it("shows a stored +98 mobile the way people type it", () => {
    assert.equal(contactForDisplay("+989121234567"), "09121234567");
  });

  it("leaves emails and other numbers as they are", () => {
    assert.equal(
      contactForDisplay("someone@example.com"),
      "someone@example.com",
    );
    assert.equal(contactForDisplay("+14155550100"), "+14155550100");
  });
});

describe("invite helpers", () => {
  it("treats a pending invite as waiting", () => {
    assert.equal(isPendingInvite(invite({ status: "pending" })), true);
    assert.equal(isPendingInvite(invite({ status: "Pending" })), true);
  });

  it("drops invites that are finished or accepted", () => {
    assert.equal(isPendingInvite(invite({ status: "revoked" })), false);
    assert.equal(isPendingInvite(invite({ status: "expired" })), true);
    assert.equal(
      isPendingInvite(
        invite({ status: "pending", accepted_at: "2026-11-02T00:00:00Z" }),
      ),
      false,
    );
  });

  it("shows the phone or the email, and a member tier when the API sends none", () => {
    assert.equal(
      inviteContact(invite({ phone: "+989121234567" })),
      "+989121234567",
    );
    assert.equal(
      inviteContact(invite({ phone: undefined, email: "a@b.co" })),
      "a@b.co",
    );
    assert.equal(
      inviteContact(invite({ phone: undefined, email: undefined })),
      "",
    );
    assert.equal(inviteTier(invite({ tier: "admin" })), "admin");
    assert.equal(inviteTier(invite({ tier: undefined })), "member");
  });

  it("validates an invite email", () => {
    assert.equal(isValidInviteEmail(" someone@example.com "), true);
    assert.equal(isValidInviteEmail("someone@example"), false);
    assert.equal(isValidInviteEmail("some one@example.com"), false);
    assert.equal(isValidInviteEmail(`${"a".repeat(320)}@example.com`), false);
  });

  it("names a member by the first non-empty of name, phone, email", () => {
    assert.equal(
      memberDisplayName(
        {
          display_name: " Sara  Ahmadi ",
          phone: "+989121112233",
          email: "s@x.example",
        },
        "en",
      ),
      "Sara Ahmadi",
    );
    assert.equal(
      memberDisplayName(
        { display_name: "", phone: "+989121112233", email: "s@x.example" },
        "en",
      ),
      "09121112233",
    );
    assert.equal(
      memberDisplayName(
        { display_name: null, phone: null, email: "s@x.example" },
        "en",
      ),
      "s@x.example",
    );
  });

  it("never returns the subject id, even with no name, phone or email", () => {
    const subject = "11111111-2222-3333-4444-555555555555";
    const member = { subject, display_name: "" } as Member;
    for (const locale of ["fa", "en"] as const) {
      const name = memberDisplayName(member, locale);
      assert.equal(name, messages[locale].memberUnnamed);
      assert.equal(name.includes("1111"), false);
    }
  });

  it("localizes a phone to the reader's digits", () => {
    assert.equal(
      memberDisplayName({ display_name: "", phone: "+989121112233" }, "fa"),
      "۰۹۱۲۱۱۱۲۲۳۳",
    );
  });
});

describe("inviteState", () => {
  const now = new Date("2026-11-14T12:00:00Z");
  const future = "2026-11-20T12:00:00Z";
  const past = "2026-11-10T12:00:00Z";

  it("is pending for a live invite", () => {
    assert.equal(
      inviteState(invite({ status: "pending", expires_at: future }), now),
      "pending",
    );
  });

  it("is accepted when accepted_at is set or the status says so", () => {
    assert.equal(
      inviteState(invite({ status: "pending", accepted_at: past }), now),
      "accepted",
    );
    assert.equal(
      inviteState(invite({ status: " Accepted " }), now),
      "accepted",
    );
    assert.equal(inviteState(invite({ status: "used" }), now), "accepted");
  });

  it("is expired when the status says so", () => {
    assert.equal(inviteState(invite({ status: "expired" }), now), "expired");
  });

  it("is expired for a pending invite whose expiry has passed", () => {
    assert.equal(
      inviteState(invite({ status: "pending", expires_at: past }), now),
      "expired",
    );
  });

  it("is revoked for cancelled, canceled, declined and revoked", () => {
    for (const status of ["cancelled", "CANCELED", "declined", "revoked"]) {
      assert.equal(inviteState(invite({ status }), now), "revoked");
    }
  });

  it("keeps an unknown status word pending", () => {
    assert.equal(inviteState(invite({ status: "on_hold" }), now), "pending");
  });

  it("treats an invalid expiry string as not expired", () => {
    assert.equal(
      inviteState(invite({ status: "pending", expires_at: "not a date" }), now),
      "pending",
    );
  });

  it("defaults the clock to now", () => {
    assert.equal(
      inviteState(invite({ status: "pending", expires_at: past })),
      "expired",
    );
    assert.equal(
      inviteState(
        invite({ status: "pending", expires_at: "2999-01-01T00:00:00Z" }),
      ),
      "pending",
    );
  });
});

describe("isPendingInvite and expiry", () => {
  it("keeps a timed-out invite in the list, where inviteState marks it expired", () => {
    const now = new Date("2026-11-14T12:00:00Z");
    const timedOut = invite({
      status: "pending",
      expires_at: "2026-11-10T00:00:00Z",
    });
    assert.equal(isPendingInvite(timedOut), true);
    assert.equal(inviteState(timedOut, now), "expired");
  });

  it("reads a revoked invite as revoked even after its expiry time", () => {
    const now = new Date("2026-11-14T12:00:00Z");
    assert.equal(
      inviteState(
        invite({ status: "revoked", expires_at: "2026-11-10T00:00:00Z" }),
        now,
      ),
      "revoked",
    );
  });
});

describe("sortPendingInvites and resendNeedsRole", () => {
  const now = new Date("2026-11-22T12:00:00Z");
  const future = "2026-12-01T00:00:00Z";
  const past = "2026-11-01T00:00:00Z";

  it("lists pending invitations before expired ones, keeping the API order", () => {
    const sorted = sortPendingInvites(
      [
        invite({ id: "old-1", expires_at: past }),
        invite({ id: "new-1", expires_at: future }),
        invite({ id: "old-2", status: "expired" }),
        invite({ id: "new-2", expires_at: future }),
      ],
      now,
    ).map((item) => item.id);
    assert.deepEqual(sorted, ["new-1", "new-2", "old-1", "old-2"]);
  });

  it("asks for the form when a member invitation has no stored role", () => {
    assert.equal(resendNeedsRole(invite({ tier: "member" })), true);
    assert.equal(
      resendNeedsRole(invite({ tier: "member", role: "staff" })),
      false,
    );
    assert.equal(resendNeedsRole(invite({ tier: "admin" })), false);
    assert.equal(resendNeedsRole(invite({ tier: "owner" })), false);
  });
});

describe("contactText", () => {
  const fa = (value: string) =>
    value
      .replace(/\d/g, (d) => "۰۱۲۳۴۵۶۷۸۹".charAt(Number(d)))
      .replace(/\./g, "٫");

  it("localizes a phone and leaves an email as written", () => {
    assert.equal(contactText("+989121112233", fa), "۰۹۱۲۱۱۱۲۲۳۳");
    assert.equal(contactText("a.b1@x.example", fa), "a.b1@x.example");
  });
});
