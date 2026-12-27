import AuditPage from "@falak/console/app/audit/page";
import PlansPage from "@falak/console/app/plans/page";
import RequestsPage from "@falak/console/app/requests/page";
import TenantsPage from "@falak/console/app/tenants/page";
import UsersPage from "@falak/console/app/users/page";
import { ConsoleShell } from "@falak/console/components/shell/ConsoleShell";
import { TenantDetailView } from "@falak/console/components/tenants/TenantDetailView";
import { UserDetail } from "@falak/console/components/users/UserDetail";
import { I18nProvider as ConsoleI18nProvider } from "@falak/console/lib/i18n";
import { client } from "@falak/core/api/generated/client";
import type { Decorator, Meta, StoryObj } from "@storybook/react-vite";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import {
  type ConsoleMockOptions,
  installConsoleApiMock,
  MOCK_CONSOLE_TENANT_ID,
  MOCK_CONSOLE_USER_ID,
} from "../../mocks/console-mock";
import { resetStorybookRouter } from "../../shims/next-navigation";

declare module "@storybook/react-vite" {
  interface Parameters {
    consoleMock?: ConsoleMockOptions;
    consolePath?: string;
  }
}

const withConsoleShell: Decorator = (Story, context) => {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false, staleTime: Infinity } },
  });
  client.setConfig({ baseUrl: "/api-proxy" });
  installConsoleApiMock(context.parameters.consoleMock);
  resetStorybookRouter({
    pathname: context.parameters.consolePath ?? "/tenants",
  });

  return (
    <QueryClientProvider client={queryClient}>
      <ConsoleI18nProvider>
        <Story />
      </ConsoleI18nProvider>
    </QueryClientProvider>
  );
};

const meta: Meta = {
  title: "Pages/Console",
  parameters: {
    layout: "fullscreen",
    falakStandaloneLayout: true,
    consolePath: "/tenants",
  },
  decorators: [withConsoleShell],
};

export default meta;
type Story = StoryObj;

export const Tenants: Story = {
  parameters: { consolePath: "/tenants" },
  render: () => <TenantsPage />,
};

export const TenantsEmpty: Story = {
  parameters: { consolePath: "/tenants", consoleMock: { mode: "empty" } },
  render: () => <TenantsPage />,
};

export const TenantsSignedOut: Story = {
  parameters: {
    consolePath: "/tenants",
    consoleMock: { authState: "signedOut" },
  },
  render: () => <TenantsPage />,
};

export const TenantsForbidden: Story = {
  parameters: {
    consolePath: "/tenants",
    consoleMock: { authState: "forbidden" },
  },
  render: () => <TenantsPage />,
};

export const TenantDetail: Story = {
  parameters: { consolePath: `/tenants/${MOCK_CONSOLE_TENANT_ID}` },
  render: () => (
    <ConsoleShell>
      <TenantDetailView orgID={MOCK_CONSOLE_TENANT_ID} />
    </ConsoleShell>
  ),
};

export const Users: Story = {
  parameters: { consolePath: "/users" },
  render: () => <UsersPage />,
};

export const UserDetailPage: Story = {
  name: "User Detail",
  parameters: { consolePath: `/users/${MOCK_CONSOLE_USER_ID}` },
  render: () => (
    <ConsoleShell>
      <UserDetail userID={MOCK_CONSOLE_USER_ID} />
    </ConsoleShell>
  ),
};

export const Plans: Story = {
  parameters: { consolePath: "/plans" },
  render: () => <PlansPage />,
};

export const Requests: Story = {
  parameters: { consolePath: "/requests" },
  render: () => <RequestsPage />,
};

export const Audit: Story = {
  parameters: { consolePath: "/audit" },
  render: () => <AuditPage />,
};
