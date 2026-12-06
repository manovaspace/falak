import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  tipPayoutFormDefaults,
  tipPayoutFormSchema,
  toTipPayoutInput,
} from "./tip-payout-form";

describe("tipPayoutFormSchema", () => {
  it("requires a selected staffId", () => {
    assert.equal(tipPayoutFormSchema.safeParse({ staffId: "" }).success, false);
    assert.equal(
      tipPayoutFormSchema.safeParse({ staffId: "party-1" }).success,
      true,
    );
  });

  it("maps defaults and TipPayoutInput", () => {
    assert.deepEqual(tipPayoutFormDefaults(), { staffId: "" });
    assert.deepEqual(
      toTipPayoutInput({
        siteId: "site-1",
        staffId: "party-1",
        idempotencyKey: "key-1",
      }),
      {
        site_id: "site-1",
        pool: "person",
        person_party_id: "party-1",
        kind: "cash",
        idempotency_key: "key-1",
      },
    );
  });
});
