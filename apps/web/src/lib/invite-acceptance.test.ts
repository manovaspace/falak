import assert from "node:assert/strict";
import { describe, it } from "node:test";
import type { InvitePreview } from "@falak/core/api/generated";
import {
  acceptInviteSignedIn,
  acceptInviteWithSignup,
  accountPath,
  checkDisplayName,
  checkNewPassword,
  formatInviteExpiry,
  inviteTierHelpKey,
  otherHostInviteUrl,
  previewInvite,
  requestInvitePhoneCode,
  signInIdentifierKind,
  tokenFromFragment,
  tokenFromInput,
} from "./invite-acceptance";

const TOKEN = "fake-fake_FAKE";

function json(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "content-type": "application/json" },
  });
}

function empty(status: number): Response {
  return new Response(null, { status });
}

function fakeFetch(answer: Response | Error) {
  const calls: { url: string; init: RequestInit | undefined }[] = [];
  const impl = (async (input: RequestInfo | URL, init?: RequestInit) => {
    calls.push({ url: String(input), init });
    if (answer instanceof Error) throw answer;
    return answer.clone();
  }) as typeof fetch;
  return { impl, calls };
}

const PREVIEW: InvitePreview = {
  org_id: "org-1",
  org_name: "Anabi",
  org_slug: "anabi",
  role: "admin",
  expires_at: "2026-11-30T10:00:00Z",
  channel: "phone",
  account_exists: true,
};

describe("token from the URL fragment", () => {
  it("reads the token after the hash, unchanged", () => {
    assert.equal(tokenFromFragment(`#${TOKEN}`), TOKEN);
    assert.equal(tokenFromFragment("#a%2Fb"), "a%2Fb");
  });

  it("returns null for an empty fragment or one with spaces", () => {
    assert.equal(tokenFromFragment(""), null);
    assert.equal(tokenFromFragment("#"), null);
    assert.equal(tokenFromFragment("# spaced"), null);
  });
});

describe("token from typed or pasted input", () => {
  it("takes the part after # from a pasted full link", () => {
    assert.equal(
      tokenFromInput(`https://anabi.falak.demo.manova.space/invite#${TOKEN}`),
      TOKEN,
    );
  });

  it("accepts a bare code and trims it", () => {
    assert.equal(tokenFromInput(`  ${TOKEN}  `), TOKEN);
  });

  it("returns null when nothing usable is left", () => {
    assert.equal(tokenFromInput(""), null);
    assert.equal(tokenFromInput("   "), null);
    assert.equal(tokenFromInput("#"), null);
    assert.equal(tokenFromInput("https://x.test/invite#"), null);
    assert.equal(tokenFromInput("abc def"), null);
  });
});

describe("host check for the invited organization", () => {
  it("names the same path on the organization's tenant host, token in the fragment", () => {
    assert.equal(
      otherHostInviteUrl({
        protocol: "https:",
        host: "fryto.falak.demo.manova.space",
        pathname: "/invite",
        orgSlug: "anabi",
        token: TOKEN,
      }),
      `https://anabi.falak.demo.manova.space/invite#${TOKEN}`,
    );
  });

  it("keeps the port of a development host", () => {
    assert.equal(
      otherHostInviteUrl({
        protocol: "http:",
        host: "fryto.localhost:10102",
        pathname: "/invite",
        orgSlug: "anabi",
        token: TOKEN,
      }),
      `http://anabi.localhost:10102/invite#${TOKEN}`,
    );
  });

  it("returns null when the page already is on the organization's host", () => {
    assert.equal(
      otherHostInviteUrl({
        protocol: "https:",
        host: "anabi.falak.demo.manova.space",
        pathname: "/invite",
        orgSlug: "anabi",
        token: TOKEN,
      }),
      null,
    );
  });

  it("returns null on a host that names no tenant", () => {
    assert.equal(
      otherHostInviteUrl({
        protocol: "https:",
        host: "falak.demo.manova.space",
        pathname: "/invite",
        orgSlug: "anabi",
        token: TOKEN,
      }),
      null,
    );
    assert.equal(
      otherHostInviteUrl({
        protocol: "http:",
        host: "localhost:10102",
        pathname: "/invite",
        orgSlug: "anabi",
        token: TOKEN,
      }),
      null,
    );
  });
});

describe("account path and identifier kind", () => {
  it("signs an existing account in and creates a new one otherwise", () => {
    assert.equal(accountPath(PREVIEW), "sign-in");
    assert.equal(accountPath({ ...PREVIEW, account_exists: false }), "sign-up");
    const { account_exists: _omitted, ...withoutFlag } = PREVIEW;
    assert.equal(accountPath(withoutFlag), "sign-up");
  });

  it("asks for a phone only on the phone channel", () => {
    assert.equal(signInIdentifierKind("phone"), "phone");
    assert.equal(signInIdentifierKind("email"), "email");
    assert.equal(signInIdentifierKind(undefined), "email");
    assert.equal(signInIdentifierKind("sms-gateway-x"), "email");
  });
});

describe("tier help copy", () => {
  it("has one description per tier", () => {
    assert.equal(inviteTierHelpKey("owner"), "inviteTierHelpOwner");
    assert.equal(inviteTierHelpKey("admin"), "inviteTierHelpAdmin");
    assert.equal(inviteTierHelpKey("member"), "inviteTierHelpMember");
  });
});

describe("expiry date", () => {
  it("is a Jalali date with Persian digits in Persian", () => {
    const text = formatInviteExpiry("2026-11-30T10:00:00Z", "fa");
    assert.ok(text);
    assert.match(text, /۱۴۰۵/);
    assert.doesNotMatch(text, /[0-9]/);
  });

  it("is a Gregorian date with the year in English", () => {
    const text = formatInviteExpiry("2026-11-30T10:00:00Z", "en");
    assert.ok(text);
    assert.match(text, /2026/);
    assert.match(text, /November/);
  });

  it("is null for a time that does not parse", () => {
    assert.equal(formatInviteExpiry("not a date", "en"), null);
  });
});

describe("display name and new password rules", () => {
  it("requires a display name of 1 to 200 characters after trimming", () => {
    assert.equal(checkDisplayName(""), "required");
    assert.equal(checkDisplayName("   "), "required");
    assert.equal(checkDisplayName("علی"), null);
    assert.equal(checkDisplayName("a".repeat(200)), null);
    assert.equal(checkDisplayName("a".repeat(201)), "too-long");
  });

  it("requires at least 8 characters after trimming", () => {
    assert.equal(checkNewPassword(""), "required");
    assert.equal(checkNewPassword("        "), "required");
    assert.equal(checkNewPassword("1234567"), "too-short");
    assert.equal(checkNewPassword("  1234567  "), "too-short");
    assert.equal(checkNewPassword("12345678"), null);
  });
});

describe("previewInvite", () => {
  it("returns the preview and posts the token in the body only", async () => {
    const { impl, calls } = fakeFetch(json(PREVIEW));
    const result = await previewInvite(TOKEN, impl);
    assert.equal(result.ok, true);
    if (result.ok) assert.deepEqual(result.preview, PREVIEW);
    assert.equal(calls.length, 1);
    assert.equal(calls[0]?.url, "/api/v1/public/invites/preview");
    assert.ok(!calls[0]?.url.includes(TOKEN));
    assert.deepEqual(JSON.parse(String(calls[0]?.init?.body)), {
      token: TOKEN,
    });
    assert.equal(calls[0]?.init?.cache, "no-store");
    assert.equal(calls[0]?.init?.referrerPolicy, "no-referrer");
  });

  it("maps 400, 404 and 410 to invalid", async () => {
    for (const status of [400, 404, 410]) {
      const { impl } = fakeFetch(json({ error: "x" }, status));
      assert.deepEqual(await previewInvite(TOKEN, impl), {
        ok: false,
        reason: "invalid",
      });
    }
  });

  it("maps 429 to rate-limited", async () => {
    const { impl } = fakeFetch(json({ error: "x" }, 429));
    assert.deepEqual(await previewInvite(TOKEN, impl), {
      ok: false,
      reason: "rate-limited",
    });
  });

  it("maps server errors and network failures to unavailable", async () => {
    const serverError = fakeFetch(json({ error: "x" }, 502));
    assert.deepEqual(await previewInvite(TOKEN, serverError.impl), {
      ok: false,
      reason: "unavailable",
    });
    const network = fakeFetch(new TypeError("offline"));
    assert.deepEqual(await previewInvite(TOKEN, network.impl), {
      ok: false,
      reason: "unavailable",
    });
  });

  it("treats an answer without the organization fields as unavailable", async () => {
    const { impl } = fakeFetch(json({ org_name: "Anabi" }));
    assert.deepEqual(await previewInvite(TOKEN, impl), {
      ok: false,
      reason: "unavailable",
    });
  });
});

describe("acceptInviteWithSignup", () => {
  const input = { token: TOKEN, displayName: "  Sara  ", password: "12345678" };

  it("returns the org and the sign-in identifier", async () => {
    const { impl, calls } = fakeFetch(
      json(
        {
          user_id: "u-1",
          org_id: "org-1",
          invite_id: "i-1",
          role: "admin",
          identifier: "+989121234567",
        },
        201,
      ),
    );
    assert.deepEqual(await acceptInviteWithSignup(input, impl), {
      ok: true,
      orgId: "org-1",
      identifier: "+989121234567",
    });
    assert.equal(calls[0]?.url, "/api/v1/public/invites/accept");
    assert.deepEqual(JSON.parse(String(calls[0]?.init?.body)), {
      token: TOKEN,
      display_name: "Sara",
      password: "12345678",
    });
  });

  it("returns a null identifier from an older server", async () => {
    const { impl } = fakeFetch(json({ user_id: "u", org_id: "org-1" }, 201));
    assert.deepEqual(await acceptInviteWithSignup(input, impl), {
      ok: true,
      orgId: "org-1",
      identifier: null,
    });
  });

  it("maps each refusal", async () => {
    const cases: [number, string][] = [
      [409, "account-exists"],
      [400, "invalid"],
      [404, "invalid"],
      [403, "sign-up-disabled"],
      [429, "rate-limited"],
      [502, "unavailable"],
    ];
    for (const [status, reason] of cases) {
      const { impl } = fakeFetch(json({ error: "x" }, status));
      assert.deepEqual(await acceptInviteWithSignup(input, impl), {
        ok: false,
        reason,
      });
    }
  });

  it("maps a 403 workspace_full to workspace-full and another 403 to sign-up-disabled", async () => {
    const { impl: full } = fakeFetch(
      json({ statusCode: 403, error: "workspace_full" }, 403),
    );
    assert.deepEqual(await acceptInviteWithSignup(input, full), {
      ok: false,
      reason: "workspace-full",
    });
    const { impl: disabled } = fakeFetch(
      json({ statusCode: 403, error: "sign_up_disabled" }, 403),
    );
    assert.deepEqual(await acceptInviteWithSignup(input, disabled), {
      ok: false,
      reason: "sign-up-disabled",
    });
  });

  it("treats a network failure as unavailable", async () => {
    const { impl } = fakeFetch(new TypeError("offline"));
    assert.deepEqual(await acceptInviteWithSignup(input, impl), {
      ok: false,
      reason: "unavailable",
    });
  });
});

describe("acceptInviteSignedIn", () => {
  it("returns the organization of the accepted invitation", async () => {
    const request = async () =>
      json({ invite: { id: "i-1", org_id: "org-1", status: "accepted" } });
    assert.deepEqual(await acceptInviteSignedIn(TOKEN, request), {
      ok: true,
      orgId: "org-1",
    });
  });

  it("maps 400 and 404 to not-for-account, and a rate limit to unavailable", async () => {
    for (const status of [400, 404]) {
      const refused = async () => empty(status);
      assert.deepEqual(await acceptInviteSignedIn(TOKEN, refused), {
        ok: false,
        reason: "not-for-account",
      });
    }
    const limited = async () => empty(429);
    assert.deepEqual(await acceptInviteSignedIn(TOKEN, limited), {
      ok: false,
      reason: "unavailable",
    });
  });

  it("maps a 403 workspace_full to workspace-full, and another 403 to unavailable", async () => {
    const full = async () =>
      json({ statusCode: 403, error: "workspace_full" }, 403);
    assert.deepEqual(await acceptInviteSignedIn(TOKEN, full), {
      ok: false,
      reason: "workspace-full",
    });
    const forbidden = async () =>
      json({ statusCode: 403, error: "forbidden" }, 403);
    assert.deepEqual(await acceptInviteSignedIn(TOKEN, forbidden), {
      ok: false,
      reason: "unavailable",
    });
  });

  it("treats a server error, a bad answer or a failed request as unavailable", async () => {
    const serverError = async () => empty(500);
    assert.deepEqual(await acceptInviteSignedIn(TOKEN, serverError), {
      ok: false,
      reason: "unavailable",
    });
    const noOrg = async () => json({ invite: {} });
    assert.deepEqual(await acceptInviteSignedIn(TOKEN, noOrg), {
      ok: false,
      reason: "unavailable",
    });
    const failed = async () => {
      throw new TypeError("offline");
    };
    assert.deepEqual(await acceptInviteSignedIn(TOKEN, failed), {
      ok: false,
      reason: "unavailable",
    });
  });
});

describe("requestInvitePhoneCode", () => {
  it("returns the expiry and posts the token in the body only", async () => {
    const { impl, calls } = fakeFetch(
      json({ expires_at: "2026-11-23T10:01:00Z" }),
    );
    assert.deepEqual(await requestInvitePhoneCode(TOKEN, impl), {
      ok: true,
      expiresAt: "2026-11-23T10:01:00Z",
    });
    assert.equal(calls.length, 1);
    assert.equal(calls[0]?.url, "/api/v1/public/invites/phone-code");
    assert.ok(!calls[0]?.url.includes(TOKEN));
    assert.equal(calls[0]?.init?.method, "POST");
    assert.deepEqual(JSON.parse(String(calls[0]?.init?.body)), {
      token: TOKEN,
    });
    assert.equal(calls[0]?.init?.cache, "no-store");
    assert.equal(calls[0]?.init?.referrerPolicy, "no-referrer");
  });

  it("maps 400, 404 and 410 to invalid", async () => {
    for (const status of [400, 404, 410]) {
      const { impl } = fakeFetch(json({ error: "x" }, status));
      assert.deepEqual(await requestInvitePhoneCode(TOKEN, impl), {
        ok: false,
        failure: "invalid",
      });
    }
  });

  it("maps 429 to rate-limited", async () => {
    const { impl } = fakeFetch(json({ error: "x" }, 429));
    assert.deepEqual(await requestInvitePhoneCode(TOKEN, impl), {
      ok: false,
      failure: "rate-limited",
    });
  });

  it("maps 409, 503 and network failures to unavailable", async () => {
    for (const status of [409, 502, 503]) {
      const { impl } = fakeFetch(json({ error: "x" }, status));
      assert.deepEqual(await requestInvitePhoneCode(TOKEN, impl), {
        ok: false,
        failure: "unavailable",
      });
    }
    const network = fakeFetch(new TypeError("offline"));
    assert.deepEqual(await requestInvitePhoneCode(TOKEN, network.impl), {
      ok: false,
      failure: "unavailable",
    });
  });

  it("treats an answer without expires_at as unavailable", async () => {
    const { impl } = fakeFetch(json({ sent: true }));
    assert.deepEqual(await requestInvitePhoneCode(TOKEN, impl), {
      ok: false,
      failure: "unavailable",
    });
  });
});

describe("acceptInviteWithSignup phone code", () => {
  const input = { token: TOKEN, displayName: "Sara", password: "12345678" };

  it("sends phone_code in the body when a code is given", async () => {
    const { impl, calls } = fakeFetch(json({ org_id: "org-1" }, 201));
    await acceptInviteWithSignup({ ...input, phoneCode: "482913" }, impl);
    assert.deepEqual(JSON.parse(String(calls[0]?.init?.body)), {
      token: TOKEN,
      display_name: "Sara",
      password: "12345678",
      phone_code: "482913",
    });
  });

  it("omits phone_code when no code is given", async () => {
    const { impl, calls } = fakeFetch(json({ org_id: "org-1" }, 201));
    await acceptInviteWithSignup(input, impl);
    assert.equal(
      "phone_code" in JSON.parse(String(calls[0]?.init?.body)),
      false,
    );
  });

  it("maps the gateway's missing-code message to code-required", async () => {
    const { impl } = fakeFetch(json({ error: "phone_code is required" }, 400));
    assert.deepEqual(
      await acceptInviteWithSignup({ ...input, phoneCode: "" }, impl),
      { ok: false, reason: "code-required" },
    );
  });

  it("maps the gateway's wrong-or-expired message to code-invalid", async () => {
    const { impl } = fakeFetch(
      json({ error: "the code is wrong or expired" }, 400),
    );
    assert.deepEqual(
      await acceptInviteWithSignup({ ...input, phoneCode: "111111" }, impl),
      { ok: false, reason: "code-invalid" },
    );
  });

  it("falls back to invalid for another 400 message or an unreadable body", async () => {
    const other = fakeFetch(json({ error: "invalid request" }, 400));
    assert.deepEqual(await acceptInviteWithSignup(input, other.impl), {
      ok: false,
      reason: "invalid",
    });
    const unreadable = fakeFetch(new Response("<html>", { status: 400 }));
    assert.deepEqual(await acceptInviteWithSignup(input, unreadable.impl), {
      ok: false,
      reason: "invalid",
    });
  });
});
