import assert from "node:assert/strict";
import { describe, it } from "node:test";
import type { Member } from "@falak/core/api/generated";
import { createElement } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { I18nProvider, messages } from "../../../lib/i18n";
import {
  MemberCard,
  MemberRoles,
  MemberTierLine,
  memberTierText,
} from "./MemberListItems";

const SUBJECT = "a1b2c3d4-2222-3333-4444-555555555555";

function member(overrides: Partial<Member> = {}): Member {
  return {
    subject: SUBJECT,
    display_name: "",
    tier: "admin",
    status: "active",
    joined_at: "2026-11-01T00:00:00Z",
    roles: [],
    ...overrides,
  };
}

function render(node: ReturnType<typeof createElement>) {
  return renderToStaticMarkup(createElement(I18nProvider, null, node));
}

describe("organization access level", () => {
  it("renders the label and the tier in separate elements", () => {
    const html = render(createElement(MemberTierLine, { tier: "admin" }));
    assert.match(
      html,
      new RegExp(`<span>${messages.fa.memberOrgAccessLevel}:</span>`),
    );
    assert.match(
      html,
      new RegExp(
        `<span class="text-foreground">${messages.fa.memberTierAdmin}</span>`,
      ),
    );
  });

  it("keeps the tier apart from the Falak role of the same name", () => {
    // The Falak role admin reads «مدیر»; the organization tier reads «مدیر سازمان».
    const roles = render(
      createElement(MemberRoles, {
        member: member({
          roles: [{ key: "admin", name: "admin" }],
        }),
      }),
    );
    assert.match(roles, new RegExp(`>${messages.fa.admin}<`));
    assert.doesNotMatch(roles, new RegExp(messages.fa.memberTierAdmin));

    const tier = render(createElement(MemberTierLine, { tier: "admin" }));
    assert.doesNotMatch(tier, new RegExp(`>${messages.fa.admin}<`));
  });

  it("gives the member sheet the tier with its label, not the subject id", () => {
    const text = memberTierText("admin", (key) => messages.fa[key]);
    assert.equal(
      text,
      `${messages.fa.memberOrgAccessLevel}: ${messages.fa.memberTierAdmin}`,
    );
    assert.equal(text.includes(SUBJECT), false);
  });
});

describe("member name on the list", () => {
  it("falls back to the unnamed label and never prints the subject id", () => {
    const html = render(
      createElement(MemberCard, {
        member: member({ display_name: "" }),
        onActions: () => undefined,
      }),
    );
    assert.match(html, new RegExp(messages.fa.memberUnnamed));
    assert.equal(html.includes(SUBJECT), false);
    assert.equal(html.includes("a1b2c3d4"), false);
  });
});

describe("organization access level copy", () => {
  it("has the renamed tier, label and unnamed-member keys in fa and en", () => {
    assert.equal(messages.fa.memberOrgAccessLevel, "سطح دسترسی سازمان");
    assert.equal(messages.fa.memberTierOwner, "مالک سازمان");
    assert.equal(messages.fa.memberTierAdmin, "مدیر سازمان");
    assert.equal(messages.fa.memberTierMember, "عضو");
    assert.equal(messages.fa.memberUnnamed, "عضو بدون نام");
    assert.equal(messages.en.memberOrgAccessLevel, "Organization access level");
    assert.equal(messages.en.memberTierOwner, "Organization owner");
    assert.equal(messages.en.memberTierAdmin, "Organization admin");
    assert.equal(messages.en.memberTierMember, "Member");
    assert.equal(messages.en.memberUnnamed, "Unnamed member");
  });
});
