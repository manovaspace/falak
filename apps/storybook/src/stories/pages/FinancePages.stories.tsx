import FinanceAccountsRoute from "@falak/web/app/(ops)/finance/accounts/page";
import FinanceCategoriesRoute from "@falak/web/app/(ops)/finance/categories/page";
import FinanceCurrentAccountsRoute from "@falak/web/app/(ops)/finance/current-accounts/page";
import FinanceOverviewRoute from "@falak/web/app/(ops)/finance/page";
import FinancePaymentsRoute from "@falak/web/app/(ops)/finance/payments/page";
import FinanceReportsRoute from "@falak/web/app/(ops)/finance/reports/page";
import TransactionsRoute from "@falak/web/app/(ops)/finance/transactions/page";
import OpsLayout from "@falak/web/app/(ops)/layout";
import type { Decorator, Meta, StoryObj } from "@storybook/react-vite";
import { useEffect } from "react";
import { userEvent, within } from "storybook/test";

type FinanceStoryOverride = {
  pendingPath?: string;
  disableFinanceModule?: boolean;
  readOnlyAccounts?: boolean;
};

let baseFetch: typeof fetch | null = null;
let activeStoryId: string | null = null;
let activeOverride: FinanceStoryOverride = {};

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
    const res = await baseFetch!(input, init);
    if (
      (activeOverride.disableFinanceModule ||
        activeOverride.readOnlyAccounts) &&
      url.pathname === "/api/v1/auth/session"
    ) {
      const data = (await res.json()) as {
        modules?: string[];
        permissions?: string[];
      };
      return new Response(
        JSON.stringify({
          ...data,
          ...(activeOverride.disableFinanceModule
            ? {
                modules: (data.modules ?? []).filter((m) => m !== "finance"),
              }
            : {}),
          ...(activeOverride.readOnlyAccounts
            ? { permissions: ["finance.accounts.read"] }
            : {}),
        }),
        { status: res.status, headers: res.headers },
      );
    }
    return res;
  };
}

function withFinanceStoryOverride(override: FinanceStoryOverride): Decorator {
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
    <FinanceOverviewRoute />
  </OpsLayout>
);
const renderTransactions = () => (
  <OpsLayout>
    <TransactionsRoute />
  </OpsLayout>
);
const renderAccounts = () => (
  <OpsLayout>
    <FinanceAccountsRoute />
  </OpsLayout>
);
const renderCategories = () => (
  <OpsLayout>
    <FinanceCategoriesRoute />
  </OpsLayout>
);
const renderPayments = () => (
  <OpsLayout>
    <FinancePaymentsRoute />
  </OpsLayout>
);
const renderCurrentAccounts = () => (
  <OpsLayout>
    <FinanceCurrentAccountsRoute />
  </OpsLayout>
);

const meta: Meta = {
  title: "Pages/Finance",
  parameters: {
    layout: "fullscreen",
    falakStandaloneLayout: true,
  },
};

export default meta;

export const Home: StoryObj = {
  parameters: { falakRouter: { pathname: "/finance" } },
  render: renderHome,
};

export const HomeEmpty: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/finance" },
    falakMock: { mode: "empty" },
  },
  render: renderHome,
};

export const HomeBlocked: StoryObj = {
  decorators: [withFinanceStoryOverride({ disableFinanceModule: true })],
  parameters: { falakRouter: { pathname: "/finance" } },
  render: renderHome,
};

export const Transactions: StoryObj = {
  parameters: { falakRouter: { pathname: "/finance/transactions" } },
  render: renderTransactions,
};

export const TransactionsFryto: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/finance/transactions" },
    falakMock: { brand: "fryto" },
  },
  render: renderTransactions,
};

export const TransactionsLoading: StoryObj = {
  decorators: [withFinanceStoryOverride({ pendingPath: "/api/v1/expenses" })],
  parameters: { falakRouter: { pathname: "/finance/transactions" } },
  render: renderTransactions,
};

export const TransactionsEmpty: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/finance/transactions" },
    falakMock: { mode: "empty" },
  },
  render: renderTransactions,
};

export const TransactionsError: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/finance/transactions" },
    falakMock: { mode: "error" },
  },
  render: renderTransactions,
};

export const TransactionsBlocked: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/finance/transactions" },
    falakMock: { permissions: [] },
  },
  render: renderTransactions,
};

export const EntryDetail: StoryObj = {
  parameters: {
    falakRouter: {
      pathname: "/finance/transactions",
      search: "?transaction=99999999-9999-4999-8999-999999999901",
    },
  },
  render: renderTransactions,
};

export const Accounts: StoryObj = {
  parameters: { falakRouter: { pathname: "/finance/accounts" } },
  render: renderAccounts,
};

export const AccountsLoading: StoryObj = {
  decorators: [
    withFinanceStoryOverride({ pendingPath: "/api/v1/money-accounts" }),
  ],
  parameters: { falakRouter: { pathname: "/finance/accounts" } },
  render: renderAccounts,
};

export const AccountsEmpty: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/finance/accounts" },
    falakMock: { mode: "empty" },
  },
  render: renderAccounts,
};

export const AccountsError: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/finance/accounts" },
    falakMock: { mode: "error" },
  },
  render: renderAccounts,
};

export const AccountsBlocked: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/finance/accounts" },
    falakMock: { permissions: [] },
  },
  render: renderAccounts,
};

export const AccountDetail: StoryObj = {
  parameters: {
    falakRouter: {
      pathname: "/finance/accounts",
      search: "?open=66666666-6666-4666-8666-666666666601",
    },
  },
  render: renderAccounts,
};

export const AccountDetailReadOnly: StoryObj = {
  decorators: [withFinanceStoryOverride({ readOnlyAccounts: true })],
  parameters: {
    falakRouter: {
      pathname: "/finance/accounts",
      search: "?open=66666666-6666-4666-8666-666666666601",
    },
  },
  render: renderAccounts,
};

export const AccountReconcileHistory: StoryObj = {
  parameters: {
    falakRouter: {
      pathname: "/finance/accounts",
      search: "?open=66666666-6666-4666-8666-666666666602",
    },
  },
  render: renderAccounts,
};

export const AccountTipBoxDetail: StoryObj = {
  parameters: {
    falakRouter: {
      pathname: "/finance/accounts",
      search: "?open=66666666-6666-4666-8666-666666666603",
    },
  },
  render: renderAccounts,
};

export const AccountReconcileForm: StoryObj = {
  parameters: {
    falakRouter: {
      pathname: "/finance/accounts",
      search: "?open=66666666-6666-4666-8666-666666666601",
    },
  },
  render: renderAccounts,
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await userEvent.click(
      await canvas.findByRole(
        "button",
        { name: "شروع مغایرت‌گیری" },
        { timeout: 10_000 },
      ),
    );
  },
};

export const Categories: StoryObj = {
  parameters: { falakRouter: { pathname: "/finance/categories" } },
  render: renderCategories,
};

export const CategoriesLoading: StoryObj = {
  decorators: [
    withFinanceStoryOverride({ pendingPath: "/api/v1/expense-categories" }),
  ],
  parameters: { falakRouter: { pathname: "/finance/categories" } },
  render: renderCategories,
};

export const CategoriesEmpty: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/finance/categories" },
    falakMock: { mode: "empty" },
  },
  render: renderCategories,
};

export const CategoriesError: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/finance/categories" },
    falakMock: { mode: "error" },
  },
  render: renderCategories,
};

export const CategoriesBlocked: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/finance/categories" },
    falakMock: { permissions: [] },
  },
  render: renderCategories,
};

export const CategoryDetail: StoryObj = {
  parameters: {
    falakRouter: {
      pathname: "/finance/categories",
      search: "?open=55555555-5555-4555-8555-555555555501",
    },
  },
  render: renderCategories,
};

export const Payments: StoryObj = {
  parameters: { falakRouter: { pathname: "/finance/payments" } },
  render: renderPayments,
};

export const PaymentsLoading: StoryObj = {
  decorators: [withFinanceStoryOverride({ pendingPath: "/api/v1/payments" })],
  parameters: { falakRouter: { pathname: "/finance/payments" } },
  render: renderPayments,
};

export const PaymentsEmpty: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/finance/payments" },
    falakMock: { mode: "empty" },
  },
  render: renderPayments,
};

export const PaymentsError: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/finance/payments" },
    falakMock: { mode: "error" },
  },
  render: renderPayments,
};

export const PaymentsBlocked: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/finance/payments" },
    falakMock: { permissions: [] },
  },
  render: renderPayments,
};

export const PaymentDetail: StoryObj = {
  parameters: {
    falakRouter: {
      pathname: "/finance/payments",
      search: "?open=88888888-8888-4888-8888-888888880101",
    },
  },
  render: renderPayments,
};

export const CurrentAccounts: StoryObj = {
  parameters: { falakRouter: { pathname: "/finance/current-accounts" } },
  render: renderCurrentAccounts,
};

export const CurrentAccountsLoading: StoryObj = {
  decorators: [
    withFinanceStoryOverride({ pendingPath: "/api/v1/current-accounts" }),
  ],
  parameters: { falakRouter: { pathname: "/finance/current-accounts" } },
  render: renderCurrentAccounts,
};

export const CurrentAccountsEmpty: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/finance/current-accounts" },
    falakMock: { mode: "empty" },
  },
  render: renderCurrentAccounts,
};

export const CurrentAccountsError: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/finance/current-accounts" },
    falakMock: { mode: "error" },
  },
  render: renderCurrentAccounts,
};

export const CurrentAccountsBlocked: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/finance/current-accounts" },
    falakMock: { permissions: [] },
  },
  render: renderCurrentAccounts,
};

export const CurrentAccountDetail: StoryObj = {
  parameters: {
    falakRouter: {
      pathname: "/finance/current-accounts",
      search: "?open=aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaa01",
    },
  },
  render: renderCurrentAccounts,
};

function renderReports() {
  return (
    <OpsLayout>
      <FinanceReportsRoute />
    </OpsLayout>
  );
}

export const ReportsPnl: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/finance/reports" },
  },
  render: renderReports,
};

export const ReportsCash: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/finance/reports", search: "?tab=cash" },
  },
  render: renderReports,
};

export const ReportsTotals: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/finance/reports", search: "?tab=totals" },
  },
  render: renderReports,
};
