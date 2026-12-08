import ChequeBooksRoute from "@falak/web/app/(ops)/finance/cheques/books/page";
import ChequeCalendarRoute from "@falak/web/app/(ops)/finance/cheques/calendar/page";
import GuaranteesRoute from "@falak/web/app/(ops)/finance/cheques/guarantees/page";
import ChequesRoute from "@falak/web/app/(ops)/finance/cheques/page";
import OpsLayout from "@falak/web/app/(ops)/layout";
import type { Meta, StoryObj } from "@storybook/react-vite";
import {
  CHEQUE_ISSUED_BOUNCED_ID,
  CHEQUE_ISSUED_REGISTERED_ID,
  CHEQUE_RECEIVED_CONFIRMED_ID,
} from "../../mocks/cheque-fetch-mock";
import { ALL_PERMISSIONS } from "../../mocks/fixtures";

const CHEQUE_PERMISSIONS = [
  ...ALL_PERMISSIONS,
  "finance.cheques.read",
  "finance.cheques.write",
  "finance.cheques.settle",
  "finance.cheque_books.manage",
  "finance.guarantees.manage",
];

const renderCheques = () => (
  <OpsLayout>
    <ChequesRoute />
  </OpsLayout>
);

const openSearch = (id: string) => `?open=${id}`;

const meta: Meta = {
  title: "Pages/Cheques",
  parameters: {
    layout: "fullscreen",
    falakStandaloneLayout: true,
  },
};

export default meta;

export const Register: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/finance/cheques" },
    falakMock: { permissions: CHEQUE_PERMISSIONS },
  },
  render: renderCheques,
};

export const RegisterEmpty: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/finance/cheques" },
    falakMock: { mode: "empty", permissions: CHEQUE_PERMISSIONS },
  },
  render: renderCheques,
};

export const RegisterError: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/finance/cheques" },
    falakMock: { mode: "error", permissions: CHEQUE_PERMISSIONS },
  },
  render: renderCheques,
};

export const RegisterNotAllowed: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/finance/cheques" },
    falakMock: {
      permissions: ALL_PERMISSIONS.filter(
        (p) => !p.startsWith("finance.cheques"),
      ),
    },
  },
  render: renderCheques,
};

export const SheetDelivered: StoryObj = {
  parameters: {
    falakRouter: {
      pathname: "/finance/cheques",
      search: openSearch(CHEQUE_ISSUED_REGISTERED_ID),
    },
    falakMock: { permissions: CHEQUE_PERMISSIONS },
  },
  render: renderCheques,
};

export const SheetBounced: StoryObj = {
  parameters: {
    falakRouter: {
      pathname: "/finance/cheques",
      search: openSearch(CHEQUE_ISSUED_BOUNCED_ID),
    },
    falakMock: { permissions: CHEQUE_PERMISSIONS },
  },
  render: renderCheques,
};

export const SheetConfirmedReceived: StoryObj = {
  parameters: {
    falakRouter: {
      pathname: "/finance/cheques",
      search: openSearch(CHEQUE_RECEIVED_CONFIRMED_ID),
    },
    falakMock: { permissions: CHEQUE_PERMISSIONS },
  },
  render: renderCheques,
};

const renderChequeBooks = () => (
  <OpsLayout>
    <ChequeBooksRoute />
  </OpsLayout>
);

export const ChequeBooksList: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/finance/cheques/books" },
    falakMock: { permissions: CHEQUE_PERMISSIONS },
  },
  render: renderChequeBooks,
};

export const ChequeBookDetail: StoryObj = {
  parameters: {
    falakRouter: {
      pathname: "/finance/cheques/books",
      search: "?open=book-1",
    },
    falakMock: { permissions: CHEQUE_PERMISSIONS },
  },
  render: renderChequeBooks,
};

const renderGuarantees = () => (
  <OpsLayout>
    <GuaranteesRoute />
  </OpsLayout>
);

export const GuaranteesList: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/finance/cheques/guarantees" },
    falakMock: { permissions: CHEQUE_PERMISSIONS },
  },
  render: renderGuarantees,
};

export const GuaranteeDetail: StoryObj = {
  parameters: {
    falakRouter: {
      pathname: "/finance/cheques/guarantees",
      search: "?open=g-mock-1",
    },
    falakMock: { permissions: CHEQUE_PERMISSIONS },
  },
  render: renderGuarantees,
};

export const ChequeCalendar: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/finance/cheques/calendar" },
    falakMock: { permissions: CHEQUE_PERMISSIONS },
  },
  render: () => (
    <OpsLayout>
      <ChequeCalendarRoute />
    </OpsLayout>
  ),
};
