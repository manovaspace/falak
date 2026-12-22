import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { createEmployee, createInitialPeopleState } from "@falak/people";
import { CatalogMobileList } from "../features/inventory/CatalogMobileList";
import { PayrollPage } from "../features/people/PayrollPage";
import { PeopleProvider } from "../features/people/people-provider";
import { StaffPage } from "../features/people/StaffPage";
import type { Item } from "../lib/store";
import { opsApi } from "../shared/api";
import {
  cleanup,
  fireEvent,
  renderWithProviders,
  resetTestSession,
  screen,
  seedTestSession,
  within,
} from "../test/render";

const SAMPLE_ITEM: Item = {
  id: "item-1",
  name: { fa: "پنیر پیتزا", en: "Pizza cheese" },
  categoryId: "cat-1",
  unit: "kg",
  condition: "fridge",
  glyph: "cheese",
  color: "gold",
  active: true,
};

function makePeopleState() {
  const base = createInitialPeopleState();
  const employee = createEmployee({
    name: "Ali Mohammadi",
    nameFa: "علی محمدی",
    position: "Chef",
    positionFa: "آشپز",
    active: true,
  });
  return {
    ...base,
    employees: [employee],
  };
}

describe("catalog and people row rendering", () => {
  const originalGetPeopleDocument = opsApi.getPeopleDocument.bind(opsApi);

  afterEach(() => {
    cleanup();
    resetTestSession();
    opsApi.getPeopleDocument = originalGetPeopleDocument;
  });

  it("renders CatalogMobileList inside a flush RowList with link rows and no chevron", () => {
    const pushedDetail = { current: false };
    renderWithProviders(
      <CatalogMobileList
        catalog="items"
        rows={[SAMPLE_ITEM]}
        entityHref={(id) => `/inventory/catalog/items?id=${id}`}
        pushedDetail={pushedDetail}
      />,
    );

    const list = screen.getByRole("list");
    assert.equal(list.getAttribute("data-variant"), "flush");

    const row = within(list).getByRole("listitem");
    assert.equal(row.querySelector('[data-slot="row-chevron"]'), null);

    const link = within(list).getByRole("link", { name: /پنیر پیتزا/ });
    assert.equal(
      link.getAttribute("href"),
      "/inventory/catalog/items?id=item-1",
    );
    fireEvent.click(link);
    assert.equal(pushedDetail.current, true);
  });

  it("renders StaffPage mobile rows in a flush RowList with link Rows and no chevron", async () => {
    const peopleState = makePeopleState();
    const employee = peopleState.employees[0]!;
    seedTestSession(["people.manage", "people.payroll.read"]);
    opsApi.getPeopleDocument = async () => ({
      version: 1,
      state: peopleState,
    });

    renderWithProviders(
      <PeopleProvider>
        <StaffPage />
      </PeopleProvider>,
    );

    const list = await screen.findByRole("list");
    assert.equal(list.getAttribute("data-variant"), "flush");

    const row = within(list).getByRole("listitem");
    assert.equal(row.querySelector('[data-slot="row-chevron"]'), null);

    const link = within(list).getByRole("link", { name: /علی محمدی/ });
    assert.equal(link.getAttribute("href"), `/people/staff/${employee.id}`);
  });

  it("renders PayrollPage employees inside a flush RowList", async () => {
    const peopleState = makePeopleState();
    const employee = peopleState.employees[0]!;
    seedTestSession(["people.manage", "people.payroll.read"]);
    opsApi.getPeopleDocument = async () => ({
      version: 1,
      state: peopleState,
    });
    const origListPayslips = opsApi.listPeoplePayslips.bind(opsApi);
    opsApi.listPeoplePayslips = async (period) => ({
      period,
      payslips: [
        {
          id: "ps-row-1",
          period,
          employee_id: employee.id,
          party_id: "party-1",
          engagement_id: "eng-1",
          status: "draft",
          version: 1,
          currency: "IRR",
          allowance_minor_units: "0",
          gross_minor_units: "100000000",
          kpi_bonus_minor_units: "0",
          deduction_minor_units: "0",
          net_minor_units: "100000000",
        },
      ],
    });

    try {
      renderWithProviders(
        <PeopleProvider>
          <PayrollPage />
        </PeopleProvider>,
      );

      const list = await screen.findByRole("list");
      assert.equal(list.getAttribute("data-variant"), "flush");

      const items = within(list).getAllByRole("listitem");
      assert.equal(items.length, 1);
      assert.ok(within(items[0]!).getByText("علی محمدی"));
    } finally {
      opsApi.listPeoplePayslips = origListPayslips;
    }
  });
});
