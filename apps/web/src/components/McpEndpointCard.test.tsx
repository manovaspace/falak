import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { screen, waitFor } from "@testing-library/react";
import { renderToString } from "react-dom/server";
import { I18nProvider } from "../lib/i18n";
import { cleanup, renderWithProviders } from "../test/render";
import { McpEndpointCard } from "./McpEndpointCard";

describe("McpEndpointCard", () => {
  const originalLocation = window.location;

  afterEach(() => {
    cleanup();
    Object.defineProperty(window, "location", {
      configurable: true,
      value: originalLocation,
    });
  });

  it("renders the fallback URL on SSR and updates to demo origin after mount", async () => {
    const ssrHtml = renderToString(
      <I18nProvider>
        <McpEndpointCard />
      </I18nProvider>,
    );
    assert.match(ssrHtml, /https:\/\/mcp\.falak\.demo\.manova\.space\/mcp/);

    Object.defineProperty(window, "location", {
      configurable: true,
      value: new URL("https://auth.falak.demo.manova.space/me"),
    });

    renderWithProviders(<McpEndpointCard />, { locale: "en" });
    await waitFor(() => {
      assert.ok(screen.getByText("https://mcp.falak.demo.manova.space/mcp"));
    });
  });

  it("resolves production MCP URL after mount without SSR mismatch", async () => {
    const ssrHtml = renderToString(
      <I18nProvider>
        <McpEndpointCard />
      </I18nProvider>,
    );
    assert.match(ssrHtml, /https:\/\/mcp\.falak\.demo\.manova\.space\/mcp/);

    Object.defineProperty(window, "location", {
      configurable: true,
      value: new URL("https://auth.falak.manova.space/me"),
    });

    renderWithProviders(<McpEndpointCard />, { locale: "en" });
    await waitFor(() => {
      assert.ok(screen.getByText("https://mcp.falak.manova.space/mcp"));
    });
  });
});
