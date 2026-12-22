import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { RowList } from "@manovaspace/ui";
import { TransactionEditFields } from "../features/finance/transactions/TransactionEditFields";
import { TransactionWizardPickersSheets } from "../features/finance/transactions/TransactionWizardPickersSheets";
import type { TransactionEditOptions } from "../features/finance/transactions/use-transaction-edit-options";
import type { TransactionWizardFields } from "../features/finance/transactions/use-transaction-wizard-fields";
import type { TransactionWizardPickers } from "../features/finance/transactions/use-transaction-wizard-pickers";
import { ItemPicker } from "../features/inventory/wizards/ItemPicker";
import { notificationFeedKey } from "../features/notifications";
import { MemberActionsSheet } from "../features/org/members/MemberActionsSheet";
import { messages } from "../lib/i18n";
import { initialItemPickerState } from "../lib/item-picker";
import type { Item, Transaction } from "../lib/store";
import { transactionEditFormFrom } from "../lib/transaction-edit";
import { opsApi } from "../shared/api";
import NotificationsSheet from "../shell/NotificationsSheet";
import { OrgSwitchList } from "../shell/org-switch-list";
import {
  cleanup,
  fireEvent,
  makeTestQueryClient,
  renderWithProviders,
  screen,
  within,
} from "../test/render";
import { EntityPickerSheet } from "./wizards/EntityPicker";
import { ItemSelectCard } from "./wizards/WizardComponents";

const SAMPLE_ITEM: Item = {
  id: "item-1",
  name: { fa: "پنیر", en: "Cheese" },
  categoryId: "cat-1",
  unit: "kg",
  condition: "fridge",
  glyph: "cheese",
  color: "sage",
  active: true,
  stock: 8,
};

function makeEditPickerState(
  overrides: Partial<TransactionEditOptions["category"]> = {},
) {
  return {
    options: [],
    labelOf: () => undefined,
    query: "",
    setQuery: () => {},
    isLoading: false,
    isError: false,
    retry: () => {},
    ...overrides,
  };
}

describe("pickers and sheets row rendering", () => {
  const originalListItems = opsApi.listItems.bind(opsApi);

  afterEach(() => {
    cleanup();
    opsApi.listItems = originalListItems;
  });

  it("renders ItemSelectCard inside RowList as a selectable Row button", () => {
    let clicked = 0;
    renderWithProviders(
      <RowList variant="inset">
        <ItemSelectCard
          item={SAMPLE_ITEM}
          categoryName="لبنیات"
          selected={true}
          showStock={true}
          onClick={() => {
            clicked += 1;
          }}
        />
      </RowList>,
    );

    const list = screen.getByRole("list");
    const row = within(list).getByRole("listitem");
    assert.equal(row.getAttribute("data-selected"), "true");
    const button = within(row).getByRole("button", { name: /پنیر/ });
    assert.equal(button.getAttribute("aria-current"), "true");
    fireEvent.click(button);
    assert.equal(clicked, 1);
  });

  it("renders ItemPicker options inside an inset RowList", () => {
    renderWithProviders(
      <ItemPicker
        id="picker-test"
        page={{
          items: [SAMPLE_ITEM],
          total: 1,
          status: "ready",
          isFetching: false,
          retry: () => {},
        }}
        state={initialItemPickerState}
        onChange={() => {}}
        sorts={["nameAsc"]}
        categories={[]}
        renderItem={(item) => (
          <ItemSelectCard
            key={item.id}
            item={item}
            categoryName="لبنیات"
            selected={false}
            onClick={() => {}}
          />
        )}
      />,
    );

    const list = screen.getByRole("list");
    assert.equal(list.getAttribute("data-variant"), "inset");
    assert.ok(within(list).getByRole("button", { name: /پنیر/ }));
  });

  it("renders the stock alert groups in RowList and Row", () => {
    const queryClient = makeTestQueryClient();
    queryClient.setQueryData(notificationFeedKey("org-1"), {
      pages: [{ items: [], total: 0, page: 1, page_size: 20, unread_count: 0 }],
      pageParams: [1],
    });
    const alertItem = { id: "i1", name_fa: "شیر", name_en: "Milk", stock: 0 };
    queryClient.setQueryData(["inventory", "alert-items", "out"], {
      pages: [{ items: [alertItem], total: 1, page: 1, page_size: 20 }],
      pageParams: [1],
    });
    queryClient.setQueryData(["inventory", "alert-items", "low"], {
      pages: [{ items: [], total: 0, page: 1, page_size: 20 }],
      pageParams: [1],
    });

    const opened: string[] = [];
    renderWithProviders(
      <NotificationsSheet
        orgId="org-1"
        variant="bottom"
        stockEnabled
        onOpenInventory={(filter) => opened.push(filter)}
        onNavigate={() => {}}
        onClose={() => {}}
      />,
      { queryClient },
    );

    const dialog = screen.getByRole("dialog");
    const list = within(dialog).getByRole("list");
    assert.equal(list.getAttribute("data-variant"), "inset");
    const items = within(list).getAllByRole("listitem");
    assert.equal(items.length, 2);

    fireEvent.click(
      within(list).getByRole("button", {
        name: new RegExp(messages.fa.outOfStockItems),
      }),
    );
    assert.deepEqual(opened, ["out"]);
  });

  it("renders MemberActionsSheet as a bottom sheet with RowList and Row actions", () => {
    const taken: string[] = [];
    renderWithProviders(
      <MemberActionsSheet
        member={{
          subject: "sub-1",
          display_name: "مریم",
          tier: "member",
          status: "active",
          joined_at: "2026-11-01T00:00:00Z",
          roles: [],
        }}
        actions={{
          tierOptions: ["admin"],
          suspend: true,
          reactivate: false,
          remove: true,
        }}
        onAction={(action) => taken.push(action.kind)}
        onClose={() => {}}
      />,
    );

    const dialog = screen.getByRole("dialog");
    assert.ok(dialog.classList.contains("bottom-0"));
    assert.equal(dialog.classList.contains("max-md:h-dvh"), false);

    const lists = within(dialog).getAllByRole("list");
    assert.equal(lists.length, 2);
    fireEvent.click(
      within(dialog).getByRole("button", {
        name: messages.fa.memberActionRoles,
      }),
    );
    assert.deepEqual(taken, ["roles"]);
  });

  it("renders OrgSwitchList inside RowList with Row selection and pending state", () => {
    const selected: string[] = [];
    renderWithProviders(
      <OrgSwitchList
        orgs={[
          { id: "org-a", name: "Anabi" },
          { id: "org-b", name: "Saffron" },
        ]}
        activeOrgId="org-a"
        pendingOrgId={null}
        onSelect={(id) => selected.push(id)}
      />,
    );

    const list = screen.getByRole("list");
    assert.equal(list.getAttribute("data-variant"), "inset");
    const activeBtn = within(list).getByRole("button", { name: "Anabi" });
    assert.equal(activeBtn.getAttribute("aria-current"), "true");
    fireEvent.click(within(list).getByRole("button", { name: "Saffron" }));
    assert.deepEqual(selected, ["org-b"]);
  });

  it("renders EntityPickerSheet as a bottom sheet of RowList/Row and wires error Retry to onRetry", () => {
    let retries = 0;
    const picked: Array<string | null> = [];
    renderWithProviders(
      <EntityPickerSheet
        open={true}
        onClose={() => {}}
        title="دسته‌بندی"
        searchPlaceholder="جستجو"
        query=""
        onQueryChange={() => {}}
        options={[{ id: "c1", label: "لبنیات" }]}
        selectedId={null}
        onSelect={(id) => picked.push(id)}
        isError={true}
        onRetry={() => {
          retries += 1;
        }}
      />,
    );

    const dialog = screen.getByRole("dialog");
    assert.ok(dialog.classList.contains("bottom-0"));
    assert.equal(dialog.classList.contains("max-md:h-dvh"), false);
    assert.ok(within(dialog).getByRole("alert"));

    fireEvent.click(
      within(dialog).getByRole("button", { name: messages.fa.retry }),
    );
    assert.equal(retries, 1);

    const list = within(dialog).getByRole("list");
    fireEvent.click(within(list).getByRole("button", { name: "لبنیات" }));
    assert.deepEqual(picked, ["c1"]);
  });

  it("wires onRetry on TransactionEditFields category, account and provider EntityPickerSheets", () => {
    const retried: string[] = [];
    const noop = () => {};
    const errOption = (key: string) =>
      makeEditPickerState({ isError: true, retry: () => retried.push(key) });
    const options: TransactionEditOptions = {
      category: errOption("category"),
      account: errOption("account"),
      toAccount: makeEditPickerState(),
      provider: errOption("provider"),
      person: makeEditPickerState(),
      selectedCategory: undefined,
    };
    const transaction = {
      id: "e1",
      title: "خرید",
      categoryId: "",
      amount: 1000,
      paid: 0,
      remaining: 1000,
      status: "unpaid",
      isOverdue: false,
      payments: [],
      purchaseAt: "2026-11-01",
      uploaderSubject: "u1",
    } as unknown as Transaction;

    for (const picker of ["category", "account", "provider"] as const) {
      renderWithProviders(
        <TransactionEditFields
          transaction={transaction}
          form={transactionEditFormFrom(transaction)}
          errors={{}}
          options={options}
          picker={picker}
          onPickerChange={noop}
          onFieldChange={noop}
        />,
      );
      fireEvent.click(
        within(screen.getByRole("dialog")).getByRole("button", {
          name: messages.fa.retry,
        }),
      );
      cleanup();
    }

    assert.deepEqual(retried, ["category", "account", "provider"]);
  });

  it("wires onRetry on TransactionWizardPickersSheets category, account and provider EntityPickerSheets", () => {
    const retried: string[] = [];
    const noop = () => {};
    const fields = {
      values: {
        categoryId: "",
        accountId: "",
        toMoneyAccountId: "",
        providerId: "",
        personPartyId: "",
        siteId: "",
      },
      form: { setValue: noop },
    } as unknown as TransactionWizardFields;
    const errQuery = (key: string) => ({
      isPending: false,
      isLoading: false,
      isError: true,
      refetch: async () => {
        retried.push(key);
      },
    });
    const basePickers = {
      isCategoryPageOpen: false,
      isAccountPageOpen: false,
      isToAccountPageOpen: false,
      isProviderPageOpen: false,
      isPersonPageOpen: false,
      isAddingAccount: false,
      isAddingProvider: false,
      accountCanSave: false,
      providerCanSave: false,
      canReadParties: false,
      categoryQuery: "",
      accountQuery: "",
      toAccountQuery: "",
      providerQuery: "",
      personQuery: "",
      setCategoryQuery: noop,
      setAccountQuery: noop,
      setToAccountQuery: noop,
      setIsAddingAccount: noop,
      setAccountCanSave: noop,
      setProviderQuery: noop,
      setPersonQuery: noop,
      setIsAddingProvider: noop,
      setProviderCanSave: noop,
      accountAll: errQuery("account"),
      partiesQuery: {
        isPending: false,
        isError: false,
        refetch: async () => {},
      },
      providerList: errQuery("provider"),
      createMoneyAccount: {
        isPending: false,
        mutateAsync: async () => ({ id: "a1" }),
      },
      createProvider: {
        isPending: false,
        mutateAsync: async () => ({ id: "p1" }),
      },
      filteredCategories: [],
      accountOptions: [],
      toAccountOptions: [],
      providerOptions: [],
      personOptions: [],
      closePickers: noop,
    } as unknown as TransactionWizardPickers;

    const categoriesQuery = errQuery("category") as unknown as Parameters<
      typeof TransactionWizardPickersSheets
    >[0]["categoriesQuery"];
    for (const openPatch of [
      { isCategoryPageOpen: true },
      { isAccountPageOpen: true },
      { isProviderPageOpen: true },
    ]) {
      renderWithProviders(
        <TransactionWizardPickersSheets
          categoriesQuery={categoriesQuery}
          entryType="out"
          parsedPaid={0}
          markDirty={noop}
          fields={fields}
          pickers={{ ...basePickers, ...openPatch }}
        />,
      );
      fireEvent.click(
        within(screen.getByRole("dialog")).getByRole("button", {
          name: messages.fa.retry,
        }),
      );
      cleanup();
    }

    assert.deepEqual(retried, ["category", "account", "provider"]);
  });

  it("pins search above the scroll region, clears on empty query, and avoids touch autofocus on (pointer: coarse)", () => {
    const originalMatchMedia = window.matchMedia;
    window.matchMedia = ((query: string) => ({
      matches: query === "(pointer: coarse)",
      media: query,
      onchange: null,
      addEventListener: () => {},
      removeEventListener: () => {},
      addListener: () => {},
      removeListener: () => {},
      dispatchEvent: () => false,
    })) as typeof window.matchMedia;

    try {
      let currentQuery = "میوه";
      renderWithProviders(
        <EntityPickerSheet
          open
          onClose={() => {}}
          title="دسته‌بندی هزینه"
          searchPlaceholder="جستجوی دسته‌بندی"
          query={currentQuery}
          onQueryChange={(next) => {
            currentQuery = next;
          }}
          options={[]}
          onSelect={() => {}}
        />,
      );

      const dialog = screen.getByRole("dialog");
      const searchInput = within(dialog).getByPlaceholderText(
        "جستجوی دسته‌بندی",
      ) as HTMLInputElement;
      const scrollRegion = within(dialog).getByRole("region", {
        name: "دسته‌بندی هزینه",
      });

      assert.notEqual(document.activeElement, searchInput);
      assert.equal(scrollRegion.contains(searchInput), false);

      fireEvent.click(
        within(dialog).getByRole("button", { name: messages.fa.clearSearch }),
      );
      assert.equal(currentQuery, "");
    } finally {
      window.matchMedia = originalMatchMedia;
    }
  });
});
