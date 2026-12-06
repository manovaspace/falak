import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { messages } from "./i18n";
import { INVITE_NAME_MAX } from "./invite-acceptance";
import {
  inviteAcceptSchema,
  inviteCreateDefaults,
  inviteCreateSchema,
  inviteEmailCreateSchema,
  invitePhoneAcceptSchema,
  inviteSignInDefaults,
  inviteSignInSchema,
  toInviteSignInIdentifier,
} from "./invite-form";

function issuesOf<T>(
  schema: {
    safeParse: (input: T) => {
      success: boolean;
      error?: { issues: { path: PropertyKey[]; message: string }[] };
    };
  },
  input: T,
) {
  const result = schema.safeParse(input);
  if (result.success) return [];
  const issues = result.error?.issues ?? [];
  for (const issue of issues) {
    assert.equal(
      Object.hasOwn(messages.en, issue.message),
      true,
      `Expected MessageKey in messages.en, got ${issue.message}`,
    );
    assert.equal(
      Object.hasOwn(messages.fa, issue.message),
      true,
      `Expected MessageKey in messages.fa, got ${issue.message}`,
    );
  }
  return issues.map((issue) => `${issue.path.join(".")}: ${issue.message}`);
}

describe("inviteSignInSchema", () => {
  it("starts with empty defaults", () => {
    assert.deepEqual(inviteSignInDefaults(), { identifier: "", password: "" });
  });

  it("validates phone sign-in identifiers including Persian digits", () => {
    const schema = inviteSignInSchema("phone");
    assert.deepEqual(
      issuesOf(schema, { identifier: "09121234567", password: "secret" }),
      [],
    );
    assert.deepEqual(
      issuesOf(schema, { identifier: "۰۹۱۲۱۲۳۴۵۶۷", password: "secret" }),
      [],
    );
    assert.equal(
      toInviteSignInIdentifier("09121234567", "phone"),
      "+989121234567",
    );
    assert.deepEqual(issuesOf(schema, { identifier: "", password: "secret" }), [
      "identifier: invalidPhone",
    ]);
    assert.deepEqual(
      issuesOf(schema, { identifier: "12345", password: "secret" }),
      ["identifier: invalidPhone"],
    );
  });

  it("validates email or username sign-in identifiers", () => {
    const schema = inviteSignInSchema("email");
    assert.deepEqual(
      issuesOf(schema, { identifier: "User@Example.COM", password: "secret" }),
      [],
    );
    assert.equal(
      toInviteSignInIdentifier("  User@Example.COM ", "email"),
      "user@example.com",
    );
    assert.deepEqual(
      issuesOf(schema, { identifier: "   ", password: "secret" }),
      ["identifier: invalidIdentifier"],
    );
    assert.deepEqual(
      issuesOf(schema, { identifier: "a b", password: "secret" }),
      ["identifier: invalidIdentifier"],
    );
  });

  it("requires password after a valid identifier", () => {
    assert.deepEqual(
      issuesOf(inviteSignInSchema("email"), {
        identifier: "user@example.com",
        password: "",
      }),
      ["password: invitePasswordRequired"],
    );
    assert.deepEqual(
      issuesOf(inviteSignInSchema("phone"), {
        identifier: "09121234567",
        password: "",
      }),
      ["password: invitePasswordRequired"],
    );
  });

  it("reports identifier before password when both are empty", () => {
    assert.deepEqual(
      issuesOf(inviteSignInSchema("email"), { identifier: "", password: "" }),
      ["identifier: invalidIdentifier"],
    );
    assert.deepEqual(
      issuesOf(inviteSignInSchema("phone"), { identifier: "", password: "" }),
      ["identifier: invalidPhone"],
    );
  });
});

describe("inviteEmailCreateSchema", () => {
  it("starts with empty defaults", () => {
    assert.deepEqual(inviteCreateDefaults(), {
      name: "",
      password: "",
      phoneCode: "",
    });
  });

  it("accepts valid account creation fields and ignores phoneCode", () => {
    assert.deepEqual(
      issuesOf(inviteEmailCreateSchema, {
        name: "Ali",
        password: "password123",
        phoneCode: "",
      }),
      [],
    );
  });

  it("validates display name length and presence", () => {
    assert.deepEqual(
      issuesOf(inviteEmailCreateSchema, {
        name: "   ",
        password: "password123",
        phoneCode: "",
      }),
      ["name: inviteNameRequired"],
    );
    assert.deepEqual(
      issuesOf(inviteEmailCreateSchema, {
        name: "a".repeat(INVITE_NAME_MAX + 1),
        password: "password123",
        phoneCode: "",
      }),
      ["name: inviteNameTooLong"],
    );
  });

  it("validates new password presence and minimum length", () => {
    assert.deepEqual(
      issuesOf(inviteEmailCreateSchema, {
        name: "Ali",
        password: "   ",
        phoneCode: "",
      }),
      ["password: invitePasswordRequired"],
    );
    assert.deepEqual(
      issuesOf(inviteEmailCreateSchema, {
        name: "Ali",
        password: "1234567",
        phoneCode: "",
      }),
      ["password: invitePasswordShort"],
    );
  });

  it("reports name before password when both are missing", () => {
    assert.deepEqual(
      issuesOf(inviteCreateSchema(false), {
        name: "",
        password: "",
        phoneCode: "",
      }),
      ["name: inviteNameRequired"],
    );
  });
});

describe("invitePhoneAcceptSchema", () => {
  it("accepts a 6-digit phone code with valid name and password", () => {
    assert.deepEqual(
      issuesOf(invitePhoneAcceptSchema, {
        name: "Ali",
        password: "password123",
        phoneCode: "123456",
      }),
      [],
    );
  });

  it("requires a 6-digit phone code before checking name and password", () => {
    assert.deepEqual(
      issuesOf(invitePhoneAcceptSchema, {
        name: "",
        password: "",
        phoneCode: "",
      }),
      ["phoneCode: inviteCodeRequired"],
    );
    assert.deepEqual(
      issuesOf(inviteCreateSchema(true), {
        name: "Ali",
        password: "password123",
        phoneCode: "12345",
      }),
      ["phoneCode: inviteCodeRequired"],
    );
  });

  it("validates name and password once the phone code has 6 digits", () => {
    assert.deepEqual(
      issuesOf(invitePhoneAcceptSchema, {
        name: "",
        password: "",
        phoneCode: "123456",
      }),
      ["name: inviteNameRequired"],
    );
    assert.deepEqual(
      issuesOf(invitePhoneAcceptSchema, {
        name: "Ali",
        password: "short",
        phoneCode: "123456",
      }),
      ["password: invitePasswordShort"],
    );
  });
});

describe("inviteAcceptSchema", () => {
  it("accepts an empty object for signed-in invite acceptance", () => {
    assert.equal(inviteAcceptSchema.safeParse({}).success, true);
  });
});
