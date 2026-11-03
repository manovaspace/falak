import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { OpsApiClient } from "@fryto/ops-core";

const BRANDING = {
  display_name: "Fryto",
  primary: "#b82132",
  accent: null,
  primary_foreground: "#ffffff",
  logo_url: "/api/v1/branding/logo",
  icon_url: null,
};

type Call = {
  path: string;
  method: string;
  headers: Headers;
  body: unknown;
};

function stubClient() {
  const calls: Call[] = [];
  const client = new OpsApiClient(async (path, init) => {
    calls.push({
      path,
      method: init?.method ?? "GET",
      headers: new Headers(init?.headers),
      body: init?.body,
    });
    return new Response(JSON.stringify(BRANDING), {
      headers: { "Content-Type": "application/json" },
    });
  });
  return { client, calls };
}

describe("branding API wiring", () => {
  it("reads branding from the versioned endpoint", async () => {
    const { client, calls } = stubClient();
    const branding = await client.getBranding();
    assert.equal(calls[0]?.path, "/branding");
    assert.equal(calls[0]?.method, "GET");
    assert.equal(branding.primary, "#b82132");
  });

  it("sends the palette as JSON", async () => {
    const { client, calls } = stubClient();
    await client.updateBranding({
      display_name: "Fryto",
      primary: "#b82132",
      accent: null,
    });
    assert.equal(calls[0]?.path, "/branding");
    assert.equal(calls[0]?.method, "PUT");
    assert.match(
      calls[0]?.headers.get("Content-Type") ?? "",
      /application\/json/,
    );
    const body = JSON.parse(
      new TextDecoder().decode(calls[0]?.body as ArrayBuffer),
    );
    assert.deepEqual(body, {
      display_name: "Fryto",
      primary: "#b82132",
      accent: null,
    });
  });

  it("uploads the logo as multipart data", async () => {
    const { client, calls } = stubClient();
    const file = new File([new Uint8Array([1, 2, 3])], "logo.png", {
      type: "image/png",
    });
    await client.uploadBrandingLogo(file);
    assert.equal(calls[0]?.path, "/branding/logo");
    assert.equal(calls[0]?.method, "PUT");
    assert.match(
      calls[0]?.headers.get("Content-Type") ?? "",
      /multipart\/form-data; boundary=/,
    );
    const uploaded = calls[0]?.body;
    assert.ok(uploaded instanceof ArrayBuffer);
    assert.ok(uploaded.byteLength > 0);
  });

  it("deletes the icon through the same resource path", async () => {
    const { client, calls } = stubClient();
    await client.deleteBrandingIcon();
    assert.equal(calls[0]?.path, "/branding/icon");
    assert.equal(calls[0]?.method, "DELETE");
  });
});
