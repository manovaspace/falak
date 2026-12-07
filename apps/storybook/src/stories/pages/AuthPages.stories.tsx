import InviteRoutePage from "@falak/web/app/(auth)/invite/page";
import LoginRoutePage from "@falak/web/app/(auth)/login/page";
import type { Decorator, Meta, StoryObj } from "@storybook/react-vite";
import { useEffect } from "react";

type AuthStoryOverride = {
  pendingPath?: string;
  errorPath?: string;
  errorStatus?: number;
  emptyDemoAccounts?: boolean;
  inviteHash?: string;
  invitePreview?: {
    org_id: string;
    org_name: string;
    org_slug: string;
    role: "owner" | "admin" | "member";
    expires_at: string;
    channel?: string;
    account_exists?: boolean;
  };
};

let baseFetch: typeof fetch | null = null;
let activeStoryId: string | null = null;
let activeOverride: AuthStoryOverride = {};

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
        {
          status: activeOverride.errorStatus ?? 500,
          headers: { "Content-Type": "application/json" },
        },
      );
    }
    if (
      activeOverride.emptyDemoAccounts &&
      url.pathname === "/api/v1/auth/demo-accounts"
    ) {
      return new Response(JSON.stringify({ accounts: [] }), {
        status: 200,
        headers: { "Content-Type": "application/json" },
      });
    }
    if (
      activeOverride.invitePreview &&
      url.pathname === "/api/v1/public/invites/preview"
    ) {
      return new Response(JSON.stringify(activeOverride.invitePreview), {
        status: 200,
        headers: { "Content-Type": "application/json" },
      });
    }
    return baseFetch!(input, init);
  };
}

function withAuthStoryOverride(override: AuthStoryOverride): Decorator {
  return (Story, context) => {
    ensureFetchOverride();
    activeStoryId = context.id;
    activeOverride = override;

    if (override.inviteHash && typeof window !== "undefined") {
      if (window.location.hash !== override.inviteHash) {
        window.history.replaceState(
          null,
          "",
          `${window.location.pathname}${window.location.search}${override.inviteHash}`,
        );
      }
    }

    useEffect(() => {
      const storyId = context.id;
      return () => {
        if (activeStoryId === storyId) {
          activeStoryId = null;
          activeOverride = {};
        }
        if (
          override.inviteHash &&
          typeof window !== "undefined" &&
          window.location.hash === override.inviteHash
        ) {
          window.history.replaceState(
            null,
            "",
            `${window.location.pathname}${window.location.search}`,
          );
        }
      };
    }, [context.id]);

    return <Story />;
  };
}

const meta: Meta = {
  title: "Pages/Auth/Login",
  parameters: {
    layout: "fullscreen",
    falakStandaloneLayout: true,
    falakRouter: { pathname: "/login" },
    falakMock: { signedOut: true, brand: "fryto" },
  },
};

export default meta;

export const FrytoTenant: StoryObj = {
  render: () => <LoginRoutePage />,
};

export const PlatformDefault: StoryObj = {
  parameters: {
    falakMock: { signedOut: true, brand: "default" },
  },
  render: () => <LoginRoutePage />,
};

export const LoginLoading: StoryObj = {
  decorators: [withAuthStoryOverride({ pendingPath: "/api/v1/auth/refresh" })],
  render: () => <LoginRoutePage />,
};

export const LoginError: StoryObj = {
  decorators: [withAuthStoryOverride({ errorPath: "/api/v1/auth/refresh" })],
  render: () => <LoginRoutePage />,
};

export const LoginNoDemoAccounts: StoryObj = {
  decorators: [withAuthStoryOverride({ emptyDemoAccounts: true })],
  render: () => <LoginRoutePage />,
};

export const InviteEntry: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/invite" },
    falakMock: { signedOut: true, brand: "fryto" },
  },
  render: () => <InviteRoutePage />,
};

export const InviteLoading: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/invite" },
    falakMock: { signedOut: true, brand: "fryto" },
  },
  decorators: [
    withAuthStoryOverride({
      inviteHash: "#demo-invite-token",
      pendingPath: "/api/v1/public/invites/preview",
    }),
  ],
  render: () => <InviteRoutePage />,
};

export const InviteReady: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/invite" },
    falakMock: { signedOut: true, brand: "fryto" },
  },
  decorators: [
    withAuthStoryOverride({
      inviteHash: "#demo-invite-token",
      invitePreview: {
        org_id: "11111111-1111-4111-8111-111111111111",
        org_name: "فرایتو",
        org_slug: "fryto",
        role: "member",
        expires_at: "2027-01-01T00:00:00Z",
        channel: "email",
        account_exists: false,
      },
    }),
  ],
  render: () => <InviteRoutePage />,
};

export const InviteError: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/invite" },
    falakMock: { signedOut: true, brand: "fryto" },
  },
  decorators: [
    withAuthStoryOverride({
      inviteHash: "#demo-invite-token",
      errorPath: "/api/v1/public/invites/preview",
      errorStatus: 404,
    }),
  ],
  render: () => <InviteRoutePage />,
};

export const InviteServerUnavailable: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/invite" },
    falakMock: { signedOut: true, brand: "fryto" },
  },
  decorators: [withAuthStoryOverride({ errorPath: "/api/v1/auth/refresh" })],
  render: () => <InviteRoutePage />,
};
