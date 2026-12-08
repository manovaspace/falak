import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  buildReviewSearch,
  formatAmountLimitToman,
  memberStatusTone,
  reviewStateFromSearch,
} from "./review-query";

describe("reviewStateFromSearch", () => {
  it("defaults to permission mode when query is empty", () => {
    const state = reviewStateFromSearch("");
    assert.deepEqual(state, {
      mode: "permission",
      permission: "",
      scopeType: "",
      scopeId: "",
      subject: "",
    });
  });

  it("parses permission and member deep links", () => {
    const perm = reviewStateFromSearch(
      "mode=permission&permission=finance.entries.void&scope_type=site&scope_id=s1",
    );
    assert.equal(perm.mode, "permission");
    assert.equal(perm.permission, "finance.entries.void");
    assert.equal(perm.scopeType, "site");
    assert.equal(perm.scopeId, "s1");

    const member = reviewStateFromSearch("mode=member&subject=sub-42");
    assert.equal(member.mode, "member");
    assert.equal(member.subject, "sub-42");
    assert.equal(
      buildReviewSearch(member).toString(),
      "mode=member&subject=sub-42",
    );
  });

  it("formats amount limits in Tomans and maps member status tones", () => {
    assert.equal(
      formatAmountLimitToman(5000000, "en", (s) => s, "Toman"),
      "500,000 Toman",
    );
    assert.equal(
      formatAmountLimitToman(undefined, "en", (s) => s, "Toman"),
      "—",
    );
    assert.equal(memberStatusTone("active"), "success");
    assert.equal(memberStatusTone("suspended"), "warning");
    assert.equal(memberStatusTone("removed"), "danger");
  });
});
