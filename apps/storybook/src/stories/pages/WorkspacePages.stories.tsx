import OpsLayout from "@falak/web/app/(ops)/layout";
import HomeRoute from "@falak/web/app/(ops)/page";
import type { Decorator, Meta, StoryObj } from "@storybook/react-vite";
import { useEffect } from "react";

type WorkspaceStoryOverride = {
  pendingPath?: string;
  errorPath?: string;
  blockedPath?: string;
};

let baseFetch: typeof fetch | null = null;
let activeStoryId: string | null = null;
let activeOverride: WorkspaceStoryOverride = {};

function ensureFetchOverride() {
  if (baseFetch) return;
  baseFetch = globalThis.fetch;
  globalThis.fetch = async (input, init) => {
    const rawUrl =
      typeof input === "string"
        ? input
        : input instanceof URL
          ? input.href
          : input.url;
    const url = new URL(rawUrl, "http://falak.storybook.local");
    if (
      activeOverride.pendingPath &&
      url.pathname === activeOverride.pendingPath
    ) {
      return new Promise<Response>(() => {});
    }
    if (activeOverride.errorPath && url.pathname === activeOverride.errorPath) {
      return new Response(
        JSON.stringify({
          code: "internal_error",
          message: "simulated error mode",
        }),
        { status: 500, headers: { "Content-Type": "application/json" } },
      );
    }
    if (
      activeOverride.blockedPath &&
      url.pathname === activeOverride.blockedPath
    ) {
      return new Response(
        JSON.stringify({
          error: "org_suspended",
          message: "simulated org suspended",
        }),
        { status: 403, headers: { "Content-Type": "application/json" } },
      );
    }
    return baseFetch!(input, init);
  };
}

function withWorkspaceStoryOverride(
  override: WorkspaceStoryOverride,
): Decorator {
  return (Story, context) => {
    ensureFetchOverride();
    activeStoryId = context.id;
    activeOverride = override;

    useEffect(() => {
      const storyId = context.id;
      return () => {
        if (activeStoryId === storyId) {
          activeStoryId = null;
          activeOverride = {};
        }
      };
    }, [context.id]);

    return <Story />;
  };
}

const renderHome = () => (
  <OpsLayout>
    <HomeRoute />
  </OpsLayout>
);

const meta: Meta = {
  title: "Pages/Workspace/Launcher",
  parameters: {
    layout: "fullscreen",
    falakStandaloneLayout: true,
    falakRouter: { pathname: "/" },
  },
};

export default meta;

export const Default: StoryObj = {
  render: renderHome,
};

export const Fryto: StoryObj = {
  parameters: {
    falakMock: { brand: "fryto" },
  },
  render: renderHome,
};

export const LauncherLoading: StoryObj = {
  decorators: [
    withWorkspaceStoryOverride({ pendingPath: "/api/v1/auth/session" }),
  ],
  render: renderHome,
};

export const LauncherEmpty: StoryObj = {
  parameters: {
    falakMock: { permissions: [] },
  },
  render: renderHome,
};

export const LauncherError: StoryObj = {
  decorators: [
    withWorkspaceStoryOverride({ errorPath: "/api/v1/auth/session" }),
  ],
  render: renderHome,
};

export const LauncherBlocked: StoryObj = {
  decorators: [
    withWorkspaceStoryOverride({ blockedPath: "/api/v1/auth/session" }),
  ],
  render: renderHome,
};
