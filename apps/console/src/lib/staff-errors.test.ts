import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { OpsApiError } from "@falak/core";
import { staffOwnerContactError, staffWriteErrorKey } from "./staff-errors";

describe("staffWriteErrorKey for tenant create and owner invites", () => {
  it("maps the new API codes to their own copy", () => {
    assert.equal(
      staffWriteErrorKey(
        new OpsApiError("x", 400, undefined, "owner_contact_invalid"),
      ),
      "staff_owner_contact_invalid",
    );
    assert.equal(
      staffWriteErrorKey(new OpsApiError("x", 409, undefined, "slug_taken")),
      "staff_slug_taken",
    );
    assert.equal(
      staffWriteErrorKey(
        new OpsApiError("x", 502, undefined, "tenant_provision_incomplete"),
      ),
      "staff_tenant_provision_incomplete",
    );
  });

  it("maps the account codes to their own copy", () => {
    assert.equal(
      staffWriteErrorKey(
        new OpsApiError("x", 404, undefined, "user_not_found"),
      ),
      "staff_user_not_found",
    );
    assert.equal(
      staffWriteErrorKey(
        new OpsApiError("x", 409, undefined, "user_state_conflict"),
      ),
      "staff_user_state_conflict",
    );
    assert.equal(
      staffWriteErrorKey(
        new OpsApiError("x", 400, undefined, "invalid_reason"),
      ),
      "reason_max_length",
    );
  });

  it("maps a 503 to the service-not-configured sentence whatever the code", () => {
    assert.equal(
      staffWriteErrorKey(
        new OpsApiError("x", 503, undefined, "service_unavailable"),
      ),
      "staff_service_unavailable",
    );
  });

  it("maps an unknown code to the generic write copy", () => {
    assert.equal(
      staffWriteErrorKey(
        new OpsApiError("x", 400, undefined, "invalid_idempotency_key"),
      ),
      "staff_write_failed",
    );
  });

  it("maps a transport failure or a non-API error to the connection copy", () => {
    assert.equal(
      staffWriteErrorKey(new OpsApiError("x", 0)),
      "staff_connection_error",
    );
    assert.equal(
      staffWriteErrorKey(new Error("boom")),
      "staff_connection_error",
    );
  });

  it("the client-side contact refusal uses the owner_contact_invalid copy", () => {
    assert.equal(
      staffWriteErrorKey(staffOwnerContactError()),
      "staff_owner_contact_invalid",
    );
  });
});
