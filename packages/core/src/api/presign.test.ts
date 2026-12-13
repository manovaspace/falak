import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { OpsApiClient, OpsApiError } from "./client";

describe("OpsApiClient presigned attachment upload with fallback", () => {
  const origFetch = globalThis.fetch;

  afterEach(() => {
    globalThis.fetch = origFetch;
  });

  it("uses presign -> direct PUT -> complete when supported", async () => {
    const calls: string[] = [];
    globalThis.fetch = (async (
      input: RequestInfo | URL,
      init?: RequestInit,
    ) => {
      calls.push(`direct:${init?.method}:${String(input)}`);
      return new Response(null, { status: 200 });
    }) as typeof fetch;

    const client = new OpsApiClient(async (path, init) => {
      calls.push(`api:${init?.method}:${path}`);
      if (path.endsWith("/attachments/upload-url")) {
        return new Response(
          JSON.stringify({
            upload_id: "00000000-0000-4000-8000-000000000001",
            attempt_token: "00000000-0000-4000-8000-000000000002",
            object_key: "objects/org/1",
            put_url: "https://r2.example.com/upload",
            headers: { "Content-Type": "image/jpeg" },
            expires_at: "2026-12-13T20:00:00Z",
          }),
          { status: 200, headers: { "Content-Type": "application/json" } },
        );
      }
      if (path.endsWith("/attachments/complete")) {
        return new Response(
          JSON.stringify({
            id: "att-1",
            owner_type: "entry",
            owner_id: "e1",
            kind: "receipt",
            caption: null,
            original_filename: "r.jpg",
            media_type: "image/jpeg",
            size_bytes: 6,
            sha256: null,
            position: 0,
            created_at: "2026-12-13T19:50:00Z",
            created_by_subject: "u1",
          }),
          { status: 201, headers: { "Content-Type": "application/json" } },
        );
      }
      throw new Error(`unexpected path: ${path}`);
    });

    const file = new File(
      [new Uint8Array([0xff, 0xd8, 0xff, 0xe0, 0x00, 0x10])],
      "r.jpg",
      { type: "image/jpeg" },
    );
    const att = await client.addEntryAttachment("e1", {
      file,
      kind: "receipt",
    });
    assert.equal(att.id, "att-1");
    assert.deepEqual(calls, [
      "api:POST:/entries/e1/attachments/upload-url",
      "direct:PUT:https://r2.example.com/upload",
      "api:POST:/entries/e1/attachments/complete",
    ]);
  });

  it("falls back to multipart when presign returns 501", async () => {
    const calls: string[] = [];
    const client = new OpsApiClient(async (path, init) => {
      calls.push(`${init?.method}:${path}`);
      if (path.endsWith("/attachments/upload-url")) {
        return new Response(JSON.stringify({ error: "service_unavailable" }), {
          status: 501,
          headers: { "Content-Type": "application/json" },
        });
      }
      if (path.endsWith("/attachments")) {
        return new Response(
          JSON.stringify({
            id: "att-2",
            owner_type: "entry",
            owner_id: "e1",
            kind: "receipt",
            caption: null,
            original_filename: "r.jpg",
            media_type: "image/jpeg",
            size_bytes: 6,
            sha256: null,
            position: 0,
            created_at: "2026-12-13T19:50:00Z",
            created_by_subject: "u1",
          }),
          { status: 201, headers: { "Content-Type": "application/json" } },
        );
      }
      throw new Error(`unexpected path: ${path}`);
    });

    const file = new File(
      [new Uint8Array([0xff, 0xd8, 0xff, 0xe0, 0x00, 0x10])],
      "r.jpg",
      { type: "image/jpeg" },
    );
    const att = await client.addEntryAttachment("e1", {
      file,
      kind: "receipt",
    });
    assert.equal(att.id, "att-2");
    assert.deepEqual(calls, [
      "POST:/entries/e1/attachments/upload-url",
      "POST:/entries/e1/attachments",
    ]);
  });

  it("does not fall back when presign refuses with 403", async () => {
    const client = new OpsApiClient(async () => {
      return new Response(
        JSON.stringify({ error: "forbidden", message: "Forbidden" }),
        { status: 403, headers: { "Content-Type": "application/json" } },
      );
    });

    const file = new File(
      [new Uint8Array([0xff, 0xd8, 0xff, 0xe0, 0x00, 0x10])],
      "r.jpg",
      { type: "image/jpeg" },
    );
    await assert.rejects(
      () => client.addEntryAttachment("e1", { file, kind: "receipt" }),
      (err: unknown) => err instanceof OpsApiError && err.status === 403,
    );
  });
});
