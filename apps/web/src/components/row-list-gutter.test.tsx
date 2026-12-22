import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { afterEach, describe, it } from "node:test";
import type { IamAuditEntry, IamRole, Member } from "@falak/core/api/generated";
import { createEmployee, createInitialPeopleState } from "@falak/people";
import TransactionCategoryDetailPage from "../features/finance/transactions/TransactionCategoryDetailPage";
import { TransactionDirectory } from "../features/finance/transactions/TransactionDirectory";
import { ActivityPage } from "../features/inventory/ActivityPage";
import { lookupKeys } from "../features/inventory/api/keys";
import { CatalogMobileList } from "../features/inventory/CatalogMobileList";
import { ItemList } from "../features/inventory/ItemList";
import { LocationList } from "../features/inventory/LocationList";
import { MemberListTable } from "../features/org/members/MemberListTable";
import { AuditPage } from "../features/org/settings/AuditPage";
import { RolesPage } from "../features/org/settings/RolesPage";
import { PeopleProvider } from "../features/people/people-provider";
import { StaffPage } from "../features/people/StaffPage";
import { messages } from "../lib/i18n";
import { defaultInventoryListState } from "../lib/inventory-list";
import type { ListEmptyState, ListLabels } from "../lib/list";
import {
  defaultActivityFilter,
  type Item,
  type NamedEntity,
  type Store,
  type Transaction,
  type User,
} from "../lib/store";
import { opsApi } from "../shared/api";
import {
  cleanup,
  makeTestQueryClient,
  renderWithProviders,
  renderWithRouter,
  resetTestSession,
  screen,
  seedTestSession,
} from "../test/render";
import { ListPageSkeleton, MobileRowsSkeleton } from "./loading/Skeletons";

const SRC = path.resolve(__dirname, "..");
const GUTTER_CLASS = "[--page-gutter:0px]";
const ROW_GUTTER_CLASS = "[--ui-row-gutter:0.5rem]";

function sourceFiles(): string[] {
  return (fs.readdirSync(SRC, { recursive: true }) as string[])
    .map((entry) => entry.split(path.sep).join("/"))
    .filter((rel) => /\.(ts|tsx)$/.test(rel) && !/\.test\.(ts|tsx)$/.test(rel));
}

const TEST_LABELS = {
  page: () => "",
  showing: () => "",
  previous: "",
  next: "",
  loadMore: "",
} as ListLabels;
const TEST_EMPTY = {} as ListEmptyState;
const TEST_USER = {
  id: "u1",
  name: { fa: "علی", en: "Ali" },
  phone: "",
  role: "admin",
  active: true,
} as User;
const TEST_ITEM = {
  id: "item-1",
  name: { fa: "پنیر", en: "Cheese" },
  categoryId: "cat-1",
  unit: "kg",
  condition: "fridge",
  glyph: "cheese",
  color: "sage",
  active: true,
} as Item;
const TEST_LOCATION = {
  id: "loc-1",
  name: { fa: "انبار", en: "Storage" },
  active: true,
} as NamedEntity;
const TEST_STORE = {
  items: [TEST_ITEM],
  categories: [],
  locations: [TEST_LOCATION],
  reasons: [],
  users: [TEST_USER],
  balancesVisible: true,
} as unknown as Store;
const TEST_TRANSACTION = {
  id: "exp-1",
  title: "خرید",
  amount: 50000,
  paid: 0,
  remaining: 50000,
  status: "unpaid",
  purchaseAt: "2026-11-01",
} as unknown as Transaction;

const FLUSH_LIST_SELECTOR = '[data-slot="row-list"][data-variant="flush"]';

function assertFlushListGutter(node: Element | null, expected: boolean) {
  const list = node?.matches(FLUSH_LIST_SELECTOR)
    ? node
    : node?.closest(FLUSH_LIST_SELECTOR);
  assert.ok(list);
  assert.equal(list.getAttribute("data-bleed") === "false", expected);
}

function pageOf<T>(items: T[]) {
  return { items, total: items.length, page: 1, page_size: 50 };
}

describe("flush RowList gutter", () => {
  const savedOps = {
    listMovements: opsApi.listMovements.bind(opsApi),
    listCategories: opsApi.listCategories.bind(opsApi),
    listMembers: opsApi.listMembers.bind(opsApi),
    listIamAudit: opsApi.listIamAudit.bind(opsApi),
    listIamRoles: opsApi.listIamRoles.bind(opsApi),
    getPeopleDocument: opsApi.getPeopleDocument.bind(opsApi),
    listTransactionCategories: opsApi.listTransactionCategories.bind(opsApi),
    listTransactions: opsApi.listTransactions.bind(opsApi),
  };

  afterEach(() => {
    cleanup();
    resetTestSession();
    Object.assign(opsApi, savedOps);
  });

  it("renders synchronous EntityBrowser lists and MobileRowsSkeleton without the gutter class", () => {
    const noop = () => {};
    const sharedList = {
      labels: TEST_LABELS,
      emptyState: TEST_EMPTY,
      onPageChange: noop,
      onSizeChange: noop,
      onRetry: noop,
    };
    const member: Member = {
      subject: "sub-1",
      display_name: "زهرا",
      tier: "member",
      status: "active",
      joined_at: "2026-11-01T00:00:00Z",
      roles: [],
    };
    const views = [
      <TransactionDirectory
        key="exp"
        query={{ page: 1, size: 20, q: "", filters: {}, sort: "newest" }}
        transactions={[TEST_TRANSACTION]}
        list={{
          total: 1,
          status: "ready",
          hasMore: false,
          loadMore: noop,
          refetch: noop,
        }}
        labels={TEST_LABELS}
        emptyState={TEST_EMPTY}
        onOpen={noop}
      />,
      <ItemList
        key="item"
        items={[TEST_ITEM]}
        total={1}
        status="ready"
        list={defaultInventoryListState}
        itemsList={defaultInventoryListState}
        stockVisible={true}
        categories={[]}
        onOpenItem={noop}
        {...sharedList}
      />,
      <LocationList
        key="loc"
        locations={[TEST_LOCATION]}
        total={1}
        status="ready"
        list={defaultInventoryListState}
        onOpenLocation={noop}
        {...sharedList}
      />,
      <MemberListTable
        key="mem"
        items={[member]}
        isLoading={false}
        hasActiveFilters={false}
        canInvite={false}
        onInvite={noop}
        onClearFilters={noop}
        onActions={noop}
        t={(key) => messages.fa[key]}
      />,
      <MobileRowsSkeleton key="skel" rows={2} />,
    ];

    for (const view of views) {
      const { container } = renderWithProviders(view);
      const lists = container.querySelectorAll(
        '[data-slot="row-list"][data-variant="flush"]',
      );
      assert.ok(lists.length > 0);
      for (const list of lists) assertFlushListGutter(list, false);
      cleanup();
    }
  });

  it("renders ActivityPage flush RowList without the gutter class", async () => {
    const queryClient = makeTestQueryClient();
    queryClient.setQueryData(lookupKeys.item(TEST_ITEM.id), TEST_ITEM);
    queryClient.setQueryData(
      lookupKeys.location(TEST_LOCATION.id),
      TEST_LOCATION,
    );
    opsApi.listCategories = async () => pageOf([]);
    opsApi.listMovements = async () => ({
      ...pageOf([
        {
          id: "m1",
          batch_id: "b1",
          movement_type: "INBOUND",
          item_id: TEST_ITEM.id,
          location_id: TEST_LOCATION.id,
          quantity: 1,
          operator_id: TEST_USER.id,
          operator_name: "علی",
          created_at: "2026-11-01T10:00:00Z",
        },
      ]),
      op_total: 1,
    });

    const noop = () => {};
    renderWithProviders(
      <ActivityPage
        store={TEST_STORE}
        filter={defaultActivityFilter}
        onFilterChange={noop}
        dateRange={{ from: "" }}
        onDateRangeChange={noop}
        onOpenTransaction={noop}
        user={TEST_USER}
      />,
      { queryClient },
    );

    assertFlushListGutter(
      await screen.findByRole("link", { name: /پنیر/ }),
      false,
    );
  });

  it("renders AuditPage, RolesPage and StaffPage flush RowLists without the gutter class", async () => {
    seedTestSession([
      "iam.audit.read",
      "iam.roles.read",
      "people.manage",
      "people.payroll.read",
    ]);
    const peopleBase = createInitialPeopleState();
    const employee = createEmployee({ name: "Ali", nameFa: "علی" });

    opsApi.listMembers = async () => pageOf([]);
    opsApi.listIamAudit = async () =>
      pageOf([
        {
          id: "aud-1",
          action: "assignment.granted",
          actor_subject: "sub-1",
          target_type: "subject",
          target_id: "sub-1",
          created_at: "2026-11-01T10:00:00Z",
        } satisfies IamAuditEntry,
      ]);
    opsApi.listIamRoles = async () => [
      {
        key: "cashier",
        name: "Cashier",
        system: true,
        permissions: [],
      } satisfies IamRole,
    ];
    opsApi.getPeopleDocument = async () => ({
      version: 1,
      state: { ...peopleBase, employees: [employee] },
    });

    renderWithProviders(<AuditPage />);
    assertFlushListGutter(
      (
        await screen.findAllByText(messages.fa.auditActionAssignmentGranted)
      )[0]!,
      false,
    );
    cleanup();

    renderWithProviders(<RolesPage />);
    assertFlushListGutter(
      (await screen.findAllByText(messages.fa.roleCashier))[0]!,
      false,
    );
    cleanup();

    renderWithProviders(
      <PeopleProvider>
        <StaffPage />
      </PeopleProvider>,
    );
    const staffList = await screen.findByRole("list");
    assert.equal(staffList.getAttribute("data-variant"), "flush");
    assertFlushListGutter(staffList, false);
  });

  it("keeps the gutter class on CatalogMobileList, ListPageSkeleton and TransactionCategoryDetailPage", async () => {
    const catalog = renderWithProviders(
      <CatalogMobileList
        catalog="items"
        rows={[TEST_ITEM]}
        entityHref={(id) => `/inventory/catalog/items?id=${id}`}
        pushedDetail={{ current: false }}
      />,
    );
    assertFlushListGutter(
      catalog.container.querySelector(FLUSH_LIST_SELECTOR),
      true,
    );
    cleanup();

    const skeleton = renderWithProviders(<ListPageSkeleton rows={2} />);
    const skeletonList = skeleton.container.querySelector(FLUSH_LIST_SELECTOR);
    assert.equal(
      skeletonList?.getAttribute("data-bleed"),
      "false",
      "ListPageSkeleton must set bleed={false} on its flush RowList",
    );
    cleanup();

    seedTestSession(["finance.entries.read"]);
    opsApi.listTransactionCategories = async () =>
      [
        {
          id: "cat-1",
          nature: "transaction",
          slug: "food",
          name_fa: "مواد غذایی",
          name_en: "Food",
          field_toggles: {
            counterparty: "optional",
            person: "hidden",
            period: "hidden",
            site: "hidden",
          },
          is_active: true,
        },
      ] as never;
    opsApi.listTransactions = async () =>
      pageOf([
        {
          id: "exp-1",
          entry_type: "out",
          category_id: "cat-1",
          title: "خرید پنیر",
          amount: 50000,
          paid_amount: 0,
          remaining_amount: 50000,
          payment_status: "unpaid",
          purchase_at: "2026-11-01T10:00:00Z",
        },
      ]) as never;

    renderWithRouter(<TransactionCategoryDetailPage id="cat-1" />);
    assertFlushListGutter(
      await screen.findByRole("button", { name: /خرید پنیر/ }),
      true,
    );
  });

  it("keeps arbitrary gutter classes out of all source files", () => {
    const offenders = sourceFiles().filter((rel) => {
      const content = fs.readFileSync(path.join(SRC, rel), "utf8");
      return (
        content.includes(GUTTER_CLASS) || content.includes(ROW_GUTTER_CLASS)
      );
    });
    assert.deepEqual(offenders, []);
  });
});
