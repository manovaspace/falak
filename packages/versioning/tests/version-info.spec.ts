import { afterEach, beforeEach, describe, expect, it } from "vitest";
import type { ApiVersionMetadata, WebVersionIdentity } from "../src/types";
import {
  buildSystemInfoClipboardJson,
  fetchWebVersion,
  formatBuildTime,
  formatVisibleVersion,
  toPersianDigits,
} from "../src/version-info";

describe("formatBuildTime", () => {
  it("returns empty string for the 1970 epoch placeholder", () => {
    expect(formatBuildTime("1970-01-01T00:00:00.000Z")).toBe("");
  });

  it("returns empty string for an invalid date", () => {
    expect(formatBuildTime("not a date")).toBe("");
  });

  it("returns empty string for empty input", () => {
    expect(formatBuildTime("")).toBe("");
  });

  it("formats a valid timestamp in UTC", () => {
    const formatted = formatBuildTime("2026-09-17T04:00:00.000Z", "en-US");
    expect(formatted).toContain("2026");
    expect(formatted.endsWith(" UTC")).toBe(true);
  });

  it("formats a Persian locale in Jalali calendar and Tehran time", () => {
    expect(formatBuildTime("2026-09-03T04:45:00Z", "fa-IR")).toBe(
      "۱۲ شهریور ساعت ۰۸:۱۵",
    );
    expect(formatBuildTime("2026-12-11T15:05:00Z", "fa-IR")).toBe(
      "۲۰ آذر ساعت ۱۸:۳۵",
    );
  });
});

describe("version-info utilities", () => {
  it("converts ascii digits to Persian digits", () => {
    expect(toPersianDigits("1.2.3")).toBe("۱.۲.۳");
    expect(toPersianDigits("2026-09-17")).toBe("۲۰۲۶-۰۹-۱۷");
  });

  it("formats visible version correctly", () => {
    expect(formatVisibleVersion("0.1.0", true)).toBe("۰.۱.۰");
    expect(formatVisibleVersion("0.1.0", false)).toBe("0.1.0");
    expect(formatVisibleVersion("", true)).toBe("");
  });

  it("builds system info clipboard json without api when unavailable", () => {
    const web: WebVersionIdentity = {
      service: "web",
      version: "1.0.0",
      buildId: "abc1234",
      builtAt: "2026-09-17T00:00:00.000Z",
      environment: "production",
    };
    const json = buildSystemInfoClipboardJson(web, { status: "unavailable" });
    const parsed = JSON.parse(json);

    expect(parsed.environment).toBe("production");
    expect(parsed.web.version).toBe("1.0.0");
    expect(parsed.web.buildId).toBe("abc1234");
    expect(parsed.api).toBeUndefined();
  });

  it("builds system info clipboard json with api metadata when available", () => {
    const web: WebVersionIdentity = {
      service: "web",
      version: "1.0.0",
      buildId: "web123",
      builtAt: "2026-09-17T00:00:00.000Z",
      environment: "production",
    };
    const api: ApiVersionMetadata = {
      status: "available",
      identity: {
        service: "api",
        version: "2.0.0",
        buildId: "api456",
        builtAt: "2026-09-17T00:00:00.000Z",
        environment: "production",
        contractVersion: "1.0.0",
      },
    };
    const json = buildSystemInfoClipboardJson(web, api);
    const parsed = JSON.parse(json);

    expect(parsed.web.version).toBe("1.0.0");
    expect(parsed.api).toBeDefined();
    expect(parsed.api.version).toBe("2.0.0");
    expect(parsed.api.buildId).toBe("api456");
    expect(parsed.api.contractVersion).toBe("1.0.0");
  });
});

describe("fetchWebVersion", () => {
  const originalFetch = globalThis.fetch;

  beforeEach(() => {
    globalThis.fetch = originalFetch;
  });

  afterEach(() => {
    globalThis.fetch = originalFetch;
  });

  function stubFetch(
    impl: (url: string, init?: RequestInit) => Promise<Response>,
  ) {
    const calls: Array<{ url: string; init?: RequestInit }> = [];
    globalThis.fetch = ((url: string, init?: RequestInit) => {
      calls.push({ url, init });
      return impl(url, init);
    }) as unknown as typeof fetch;
    return calls;
  }

  function jsonResponse(body: unknown, status = 200): Response {
    return new Response(JSON.stringify(body), {
      status,
      headers: { "Content-Type": "application/json" },
    });
  }

  it("returns available identity for a web payload", async () => {
    stubFetch(async () =>
      jsonResponse({
        service: "web",
        version: "1.2.3",
        buildId: "web-abc",
        builtAt: "2026-11-20T00:00:00.000Z",
        environment: "staging",
      }),
    );

    const result = await fetchWebVersion("/api/web-version");
    expect(result).toEqual({
      status: "available",
      identity: {
        service: "web",
        version: "1.2.3",
        buildId: "web-abc",
        builtAt: "2026-11-20T00:00:00.000Z",
        environment: "staging",
      },
    });
  });

  it("normalises an unknown environment to development", async () => {
    stubFetch(async () =>
      jsonResponse({
        service: "web",
        version: "1.0.0",
        buildId: "web-abc",
        environment: "weird",
      }),
    );

    const result = await fetchWebVersion();
    expect(result.status).toBe("available");
    if (result.status === "available") {
      expect(result.identity.environment).toBe("development");
      expect(result.identity.builtAt).toBe("");
    }
  });

  it("returns unavailable for service api", async () => {
    stubFetch(async () =>
      jsonResponse({
        service: "api",
        version: "1.0.0",
        buildId: "api-abc",
      }),
    );

    expect(await fetchWebVersion()).toEqual({ status: "unavailable" });
  });

  it("returns unavailable when response is not ok", async () => {
    stubFetch(async () =>
      jsonResponse(
        { service: "web", version: "1.0.0", buildId: "web-abc" },
        500,
      ),
    );

    expect(await fetchWebVersion()).toEqual({ status: "unavailable" });
  });

  it("returns unavailable when buildId is missing", async () => {
    stubFetch(async () => jsonResponse({ service: "web", version: "1.0.0" }));

    expect(await fetchWebVersion()).toEqual({ status: "unavailable" });
  });

  it("returns unavailable when fetch throws", async () => {
    stubFetch(async () => {
      throw new TypeError("network down");
    });

    expect(await fetchWebVersion()).toEqual({ status: "unavailable" });
  });

  it("requests the endpoint with cache no-store and JSON accept header", async () => {
    const calls = stubFetch(async () =>
      jsonResponse({ service: "web", version: "1.0.0", buildId: "web-abc" }),
    );

    await fetchWebVersion("/api/web-version");

    expect(calls).toHaveLength(1);
    expect(calls[0]?.url).toBe("/api/web-version");
    expect(calls[0]?.init?.cache).toBe("no-store");
    expect(
      (calls[0]?.init?.headers as Record<string, string> | undefined)?.Accept,
    ).toBe("application/json");
  });
});
