import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { screen, waitFor } from "@testing-library/react";
import { messages } from "../../lib/i18n";
import { opsApi } from "../../shared/api";
import {
  cleanup,
  renderWithNavigation,
  seedTestSession,
} from "../../test/render";
import { EmployeeAccountBlock } from "./EmployeeAccountBlock";
import { EmployeePartyBlock } from "./EmployeePartyBlock";

describe("EmployeePartyBlock and EmployeeAccountBlock", () => {
  afterEach(() => {
    cleanup();
  });

  it("shows pending link alert when partyId is null and never leaks raw id", () => {
    seedTestSession(["people.manage", "parties.read"]);
    renderWithNavigation(
      <EmployeePartyBlock
        fallbackName="علی رضایی"
        partyId={null}
        engagementId={null}
        party={undefined}
        isLoading={false}
        isError={false}
        onRetry={() => {}}
      />,
      { pathname: "/people/staff/emp-1" },
    );
    assert.ok(screen.getByText(messages.fa.employeePartyPendingLink));
    assert.equal(document.body.textContent?.includes("emp-1"), false);
  });

  it("hides account block without finance.entries.read", () => {
    seedTestSession(["people.manage", "people.payroll.read"]);
    renderWithNavigation(
      <EmployeeAccountBlock
        partyId="party-1"
        account={undefined}
        isLoading={false}
        isError={false}
        onRetry={() => {}}
      />,
      { pathname: "/people/staff/emp-1" },
    );
    assert.equal(
      screen.queryByText(messages.fa.employeePartyAccountTitle),
      null,
    );
  });

  it("renders account balance when finance.entries.read is granted", async () => {
    seedTestSession(["people.manage", "finance.entries.read"]);
    void opsApi;
    renderWithNavigation(
      <EmployeeAccountBlock
        partyId="party-1"
        account={{
          party_id: "party-1",
          nature: "staff",
          balance_minor_units: "120000000",
          direction: "business_owes",
          scope: "org",
          opening_balance_minor_units: "0",
          movements: [],
          total: 0,
        }}
        isLoading={false}
        isError={false}
        onRetry={() => {}}
      />,
      { pathname: "/people/staff/emp-1" },
    );
    await waitFor(() => {
      assert.ok(screen.getByText(messages.fa.employeePartyAccountTitle));
    });
    assert.ok(screen.getByText(messages.fa.employeePartyOwed));
  });
});
