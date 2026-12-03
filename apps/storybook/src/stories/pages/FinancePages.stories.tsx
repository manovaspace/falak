import FinanceAccountsRoute from "@falak/web/app/(ops)/finance/accounts/page";
import FinanceCategoriesRoute from "@falak/web/app/(ops)/finance/categories/page";
import FinanceCurrentAccountsRoute from "@falak/web/app/(ops)/finance/current-accounts/page";
import ExpensesRoute from "@falak/web/app/(ops)/finance/expenses/page";
import FinanceOverviewRoute from "@falak/web/app/(ops)/finance/page";
import FinancePaymentsRoute from "@falak/web/app/(ops)/finance/payments/page";
import OpsLayout from "@falak/web/app/(ops)/layout";
import type { Meta, StoryObj } from "@storybook/react-vite";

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
  render: () => (
    <OpsLayout>
      <FinanceOverviewRoute />
    </OpsLayout>
  ),
};

export const Expenses: StoryObj = {
  parameters: { falakRouter: { pathname: "/finance/expenses" } },
  render: () => (
    <OpsLayout>
      <ExpensesRoute />
    </OpsLayout>
  ),
};

export const ExpensesFryto: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/finance/expenses" },
    falakMock: { brand: "fryto" },
  },
  render: () => (
    <OpsLayout>
      <ExpensesRoute />
    </OpsLayout>
  ),
};

export const ExpensesEmpty: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/finance/expenses" },
    falakMock: { mode: "empty" },
  },
  render: () => (
    <OpsLayout>
      <ExpensesRoute />
    </OpsLayout>
  ),
};

export const EntryDetail: StoryObj = {
  parameters: {
    falakRouter: {
      pathname: "/finance/expenses",
      search: "?expense=99999999-9999-4999-8999-999999999901",
    },
  },
  render: () => (
    <OpsLayout>
      <ExpensesRoute />
    </OpsLayout>
  ),
};

export const Accounts: StoryObj = {
  parameters: { falakRouter: { pathname: "/finance/accounts" } },
  render: () => (
    <OpsLayout>
      <FinanceAccountsRoute />
    </OpsLayout>
  ),
};

export const AccountDetail: StoryObj = {
  parameters: {
    falakRouter: {
      pathname: "/finance/accounts",
      search: "?open=66666666-6666-4666-8666-666666666601",
    },
  },
  render: () => (
    <OpsLayout>
      <FinanceAccountsRoute />
    </OpsLayout>
  ),
};

export const Categories: StoryObj = {
  parameters: { falakRouter: { pathname: "/finance/categories" } },
  render: () => (
    <OpsLayout>
      <FinanceCategoriesRoute />
    </OpsLayout>
  ),
};

export const CategoryDetail: StoryObj = {
  parameters: {
    falakRouter: {
      pathname: "/finance/categories",
      search: "?open=55555555-5555-4555-8555-555555555501",
    },
  },
  render: () => (
    <OpsLayout>
      <FinanceCategoriesRoute />
    </OpsLayout>
  ),
};

export const Payments: StoryObj = {
  parameters: { falakRouter: { pathname: "/finance/payments" } },
  render: () => (
    <OpsLayout>
      <FinancePaymentsRoute />
    </OpsLayout>
  ),
};

export const PaymentDetail: StoryObj = {
  parameters: {
    falakRouter: {
      pathname: "/finance/payments",
      search: "?open=88888888-8888-4888-8888-888888880101",
    },
  },
  render: () => (
    <OpsLayout>
      <FinancePaymentsRoute />
    </OpsLayout>
  ),
};

export const CurrentAccounts: StoryObj = {
  parameters: { falakRouter: { pathname: "/finance/current-accounts" } },
  render: () => (
    <OpsLayout>
      <FinanceCurrentAccountsRoute />
    </OpsLayout>
  ),
};

export const CurrentAccountDetail: StoryObj = {
  parameters: {
    falakRouter: {
      pathname: "/finance/current-accounts",
      search: "?open=aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaa01",
    },
  },
  render: () => (
    <OpsLayout>
      <FinanceCurrentAccountsRoute />
    </OpsLayout>
  ),
};
