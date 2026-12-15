import {
  AppVersionToast,
  DEFAULT_RELOAD_STORAGE_KEY,
  DEFAULT_STORAGE_KEY,
} from "@manovaspace/versioning";
import type { Meta, StoryObj } from "@storybook/react-vite";
import { useEffect } from "react";

const STORYBOOK_VERSION_ENDPOINT = "/__storybook__/web-version";

function MockVersionEndpoint({ children }: { children: React.ReactNode }) {
  useEffect(() => {
    try {
      window.localStorage.removeItem(DEFAULT_STORAGE_KEY);
      window.sessionStorage.removeItem(DEFAULT_RELOAD_STORAGE_KEY);
    } catch {
      // Ignore storage errors in restricted environments
    }

    const originalFetch = window.fetch.bind(window);
    window.fetch = async (input, init) => {
      const url =
        typeof input === "string"
          ? input
          : input instanceof URL
            ? input.toString()
            : input.url;
      if (url === STORYBOOK_VERSION_ENDPOINT) {
        return new Response(
          JSON.stringify({
            service: "web",
            version: "0.55.0",
            buildId: "build-0.55.0-storybook",
            builtAt: "2026-12-15T10:00:00Z",
            environment: "production",
          }),
          {
            status: 200,
            headers: { "Content-Type": "application/json" },
          },
        );
      }
      return originalFetch(input, init);
    };

    return () => {
      window.fetch = originalFetch;
    };
  }, []);

  return <>{children}</>;
}

const meta: Meta<typeof AppVersionToast> = {
  title: "Components/AppVersionToast",
  component: AppVersionToast,
  parameters: {
    layout: "fullscreen",
  },
  decorators: [
    (Story) => (
      <MockVersionEndpoint>
        <div className="min-h-screen bg-background p-6 text-sm text-muted-foreground">
          <Story />
        </div>
      </MockVersionEndpoint>
    ),
  ],
  args: {
    endpoint: STORYBOOK_VERSION_ENDPOINT,
    packageVersion: "0.54.0",
    pollIntervalMs: 0,
  },
};

export default meta;
type Story = StoryObj<typeof AppVersionToast>;

export const Persian: Story = {
  args: {
    locale: "fa",
  },
};

export const English: Story = {
  args: {
    locale: "en",
  },
};
