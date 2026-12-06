import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { SearchParamsContext } from "next/dist/shared/lib/hooks-client-context.shared-runtime";
import { messages } from "../../lib/i18n";
import { opsApi } from "../../shared/api";
import {
  cleanup,
  makeTestQueryClient,
  renderWithRouter,
  resetTestSession,
  screen,
  seedTestSession,
} from "../../test/render";
import { financePaymentKeys } from "./api/keys";
import FinancePaymentsPage from "./FinancePaymentsPage";

describe("finance payments empty hint respects record permission", () => {
  const origListPayments = opsApi.listFinancePayments.bind(opsApi);

  afterEach(() => {
    cleanup();
    resetTestSession();
    opsApi.listFinancePayments = origListPayments;
  });

  function renderEmptyPayments(permissions: string[]) {
    seedTestSession(permissions);
    const queryClient = makeTestQueryClient();
    const emptyPage = { items: [], page: 1, page_size: 100, total: 0 };
    queryClient.setQueryData(financePaymentKeys.list({}), emptyPage);
    opsApi.listFinancePayments = async () => emptyPage;

    return renderWithRouter(
      <SearchParamsContext.Provider value={new URLSearchParams()}>
        <FinancePaymentsPage />
      </SearchParamsContext.Provider>,
      { queryClient, pathname: "/finance/payments" },
    );
  }

  it("shows the write hint when the caller can record payments", () => {
    renderEmptyPayments(["finance.payments.record"]);
    assert.ok(screen.getByText(messages.fa.financePaymentsEmptyHint));
    assert.equal(
      screen.queryByText(messages.fa.financePaymentsEmptyHintReadOnly),
      null,
    );
  });

  it("shows the read-only hint when the caller cannot record payments", () => {
    renderEmptyPayments([]);
    assert.ok(screen.getByText(messages.fa.financePaymentsEmptyHintReadOnly));
    assert.equal(
      screen.queryByText(messages.fa.financePaymentsEmptyHint),
      null,
    );
  });
});
