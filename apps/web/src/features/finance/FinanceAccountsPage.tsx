"use client";

import { Button, EmptyState, RowList } from "@manovaspace/ui";
import { useDelayedLoading } from "@manovaspace/ui/loading";
import { useRouter, useSearchParams } from "next/navigation";
import {
  type ReactNode,
  useCallback,
  useEffect,
  useMemo,
  useState,
} from "react";
import AdaptiveEntityTable from "../../components/AdaptiveEntityTable";
import Icon from "../../components/Icon";
import { InlineLoadError } from "../../components/InlineLoadError";
import { SKELETON_DELAY_MS } from "../../components/loading/min-skeleton";
import { AppListPage } from "../../components/page/AppListPage";
import ResponsiveSheet from "../../components/Sheet";
import { useI18n } from "../../lib/i18n";
import { replaceListSearch } from "../../lib/list";
import { useCan } from "../../shared/capabilities";
import { usePrefetch } from "../../shared/use-prefetch";
import { useSiteOptions } from "../org";
import {
  AccountCardRow,
  AccountTableHeader,
  AccountTableRow,
} from "./AccountListRows";
import {
  useAccountReconcileListParams,
  withStaleDaysFilter,
} from "./account-list-filters";
import { moneyAccountReconciliationsQueryOptions } from "./api/account-reconciliations";
import {
  moneyAccountDetailQueryOptions,
  useCreateMoneyAccount,
  useMoneyAccounts,
} from "./api/money-accounts";
import { usePartyOptions } from "./api/parties";
import { FinanceAccountDetailSheet } from "./FinanceAccountDetailSheet";
import { MoneyAccountForm } from "./MoneyAccountForm";
import { accountSortToApi } from "./model/money-account-reconcile";
import {
  accountEndingDigits,
  canManageMoneyAccounts,
  filterMoneyAccounts,
  type MoneyAccount,
  type MoneyAccountInput,
  type MoneyAccountKindFilter,
} from "./model/money-accounts";
import { moneyAccountKindFromParam } from "./money-account-helpers";
import { PartyRowsSkeleton } from "./PartyRows";
import { usePartyListControls } from "./PartyToolbar";
import { PartyFormFooter } from "./transactions/TransactionPartyForms";
import { usePartyListState } from "./use-party-list-state";

const CREATE_FORM_ID = "money-account-create-form";

/** Typed M1 money accounts: searchable list, status/kind filter, detail sheet and create sheet. */
export default function FinanceAccountsPage() {
  const { t, localizeDigits } = useI18n();
  const can = useCan();
  const canManage = canManageMoneyAccounts(can);
  const canReadSites = can("structure.sites.read");
  const canReadParties = can("parties.read");
  const canReadSensitive = can("parties.sensitive.read");
  const router = useRouter();
  const prefetchQuery = usePrefetch();
  const searchParams = useSearchParams();
  const state = usePartyListState();
  const [kindFilter, setKindFilter] = useState<MoneyAccountKindFilter>(() =>
    moneyAccountKindFromParam(searchParams.get("kind")),
  );

  // Backward-compatible redirect from legacy `?open=<id>` links to `/[id]` (decision #1441: 3A).
  const legacyOpenId = searchParams.get("open");
  useEffect(() => {
    if (!legacyOpenId) return;
    router.replace(`/finance/accounts/${encodeURIComponent(legacyOpenId)}`);
  }, [legacyOpenId, router]);

  useEffect(() => {
    const params = new URLSearchParams(window.location.search);
    if (kindFilter === "all") params.delete("kind");
    else params.set("kind", kindFilter);
    replaceListSearch(params);
  }, [kindFilter]);

  const reconcileList = useAccountReconcileListParams();
  const list = useMoneyAccounts({
    q: state.q,
    includeInactive: true,
    staleDays: reconcileList.staleDays,
    sort: accountSortToApi(reconcileList.sort),
  });
  const { sites } = useSiteOptions(canReadSites);
  const { parties } = usePartyOptions({
    includeInactive: true,
    enabled: canReadParties,
  });

  const siteNames = useMemo(
    () => new Map(sites.map((site) => [site.id, site.name])),
    [sites],
  );
  const partyNames = useMemo(
    () => new Map(parties.map((party) => [party.id, party.displayName])),
    [parties],
  );

  const accountMetaParts = (row: MoneyAccount): string[] => {
    const siteName = row.siteId ? siteNames.get(row.siteId) : undefined;
    const holderName = row.holderPartyId
      ? partyNames.get(row.holderPartyId)
      : undefined;
    const ending = accountEndingDigits(row);
    return [
      siteName ?? (row.siteId ? undefined : t("transactionSiteWholeOrg")),
      holderName,
      row.bankName,
      ending ? `${t("accountEndingIn")} ${localizeDigits(ending)}` : undefined,
    ].filter((part): part is string => Boolean(part));
  };

  const all = useMemo(() => list.data ?? [], [list.data]);
  const rows = useMemo(
    () => filterMoneyAccounts(all, state.status, kindFilter),
    [all, state.status, kindFilter],
  );
  const loading = list.isPending;
  const showSkeleton = useDelayedLoading(loading, SKELETON_DELAY_MS);
  const [createOpen, setCreateOpen] = useState(false);
  const create = useCreateMoneyAccount();
  const [createCanSave, setCreateCanSave] = useState(false);

  const openAccount = useCallback(
    (id: string) => {
      router.push(`/finance/accounts/${encodeURIComponent(id)}`, {
        scroll: false,
      });
    },
    [router],
  );

  const prefetch = useCallback(
    (id: string) => {
      prefetchQuery(moneyAccountDetailQueryOptions(id));
      prefetchQuery(moneyAccountReconciliationsQueryOptions(id));
    },
    [prefetchQuery],
  );

  const openCreate = () => setCreateOpen(true);
  const closeCreate = () => setCreateOpen(false);
  const clearAll = () => {
    state.clearFilters();
    setKindFilter("all");
  };

  const submitCreate = async (input: MoneyAccountInput) => {
    const created = await create.mutateAsync(input);
    setCreateOpen(false);
    openAccount(created.id);
  };

  const baseControls = usePartyListControls({
    id: "finance-accounts",
    placeholder: loading
      ? t("searchFinanceAccounts")
      : t("searchFinanceAccountsCount").replace(
          "{n}",
          localizeDigits(String(rows.length)),
        ),
    searchInput: state.searchInput,
    onSearchChange: state.setSearchInput,
    status: state.status,
    onStatusChange: state.setStatus,
    kind: kindFilter,
    onKindChange: setKindFilter,
    resultCount: loading ? undefined : rows.length,
  });
  const listControls = {
    ...baseControls,
    filters: withStaleDaysFilter(baseControls.filters, {
      staleDays: reconcileList.staleDays,
      onStaleDaysChange: reconcileList.setStaleDays,
      t,
      localizeDigits,
    }),
    sort: {
      options: [
        { value: "name", label: t("accountsSortName") },
        {
          value: "oldest_reconciled",
          label: t("accountsSortOldestReconciled"),
        },
      ],
      value: reconcileList.sort,
      onValueChange: (value: string) =>
        reconcileList.setSort(
          value === "oldest_reconciled" ? "oldest_reconciled" : "name",
        ),
    },
  };

  let body: ReactNode;
  if (showSkeleton) {
    body = <PartyRowsSkeleton />;
  } else if (list.isError) {
    body = (
      <InlineLoadError
        message={t("partyLoadFailed")}
        onRetry={() => void list.refetch()}
      />
    );
  } else if (loading) {
    body = null;
  } else if (rows.length === 0) {
    body =
      all.length === 0 && !state.hasFilters && kindFilter === "all" ? (
        <EmptyState
          title={t("financeAccountsEmpty")}
          action={
            canManage ? (
              <Button
                type="button"
                variant="outline"
                size="touch"
                onClick={openCreate}
              >
                {t("addFinanceAccount")}
              </Button>
            ) : undefined
          }
        />
      ) : (
        <EmptyState
          title={t("financeAccountNoMatch")}
          action={
            <Button
              type="button"
              variant="outline"
              size="touch"
              onClick={clearAll}
            >
              {t("clearAllFilters")}
            </Button>
          }
        />
      );
  } else {
    body = (
      <AdaptiveEntityTable
        colSpan={5}
        state={{
          isLoading: false,
          isError: false,
          isEmpty: false,
          loadErrorMessage: t("partyLoadFailed"),
          emptyMessage: t("financeAccountsEmpty"),
        }}
        header={<AccountTableHeader t={t} />}
        mobile={
          <RowList variant="flush">
            {rows.map((row) => (
              <AccountCardRow
                key={row.id}
                account={row}
                metaParts={accountMetaParts(row)}
                onOpen={() => openAccount(row.id)}
                onPrefetch={() => prefetch(row.id)}
              />
            ))}
          </RowList>
        }
      >
        {rows.map((row) => (
          <AccountTableRow
            key={row.id}
            account={row}
            siteName={
              row.siteId
                ? (siteNames.get(row.siteId) ?? "")
                : t("transactionSiteWholeOrg")
            }
            onOpen={() => openAccount(row.id)}
            onPrefetch={() => prefetch(row.id)}
          />
        ))}
      </AdaptiveEntityTable>
    );
  }

  return (
    <>
      <AppListPage
        aria-label={t("financeAccounts")}
        addAction={
          canManage
            ? {
                label: t("addFinanceAccount"),
                icon: <Icon name="plus" className="size-5 shrink-0" />,
                onClick: openCreate,
              }
            : undefined
        }
        {...listControls}
      >
        {body}
      </AppListPage>

      <ResponsiveSheet
        variant="full"
        title={t("newFinanceAccount")}
        open={createOpen}
        onClose={closeCreate}
        footer={
          <PartyFormFooter
            formId={CREATE_FORM_ID}
            submitLabel={t("save")}
            disabled={!createCanSave || create.isPending}
            onCancel={closeCreate}
          />
        }
      >
        <MoneyAccountForm
          formId={CREATE_FORM_ID}
          idPrefix="money-account-create"
          sites={sites}
          parties={parties}
          canReadSites={canReadSites}
          canReadParties={canReadParties}
          canReadSensitive={canReadSensitive}
          pending={create.isPending}
          onCanSaveChange={setCreateCanSave}
          onSubmit={submitCreate}
        />
      </ResponsiveSheet>
    </>
  );
}
